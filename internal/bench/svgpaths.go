package bench

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Bounds on an SVG we are willing to read: the files come from a tool we ran,
// but the parser is also fuzzed with arbitrary input.
const (
	MaxSVGBytes = 512 << 20
	MaxSVGPaths = 5_000_000
)

// The limits in force; tests lower them to reach the refusals.
var (
	svgBytesLimit = MaxSVGBytes
	svgPathsLimit = MaxSVGPaths
)

// Path is one <path> of a VTracer SVG, reduced to what the flicker proxy
// compares: the fill colour and the bounding box of its control points.
type Path struct {
	R, G, B        uint8
	X0, Y0, X1, Y1 float64
}

// Area of the bounding box.
func (p Path) Area() float64 { return (p.X1 - p.X0) * (p.Y1 - p.Y0) }

// CX is the horizontal centre of the box.
func (p Path) CX() float64 { return (p.X0 + p.X1) / 2 }

// CY is the vertical centre of the box.
func (p Path) CY() float64 { return (p.Y0 + p.Y1) / 2 }

// ParsePaths reads the <path> elements of an SVG. An element without a d
// attribute or whose d holds no coordinate is skipped; a malformed number in d
// is an error. A missing or unreadable fill is black.
func ParsePaths(svg []byte) ([]Path, error) {
	if len(svg) > svgBytesLimit {
		return nil, errors.New("svg: file larger than the limit")
	}
	var out []Path
	rest := svg
	for {
		i := bytes.Index(rest, []byte("<path"))
		if i < 0 {
			return out, nil
		}
		rest = rest[i+5:]
		if len(rest) > 0 && rest[0] != ' ' && rest[0] != '\n' && rest[0] != '\t' && rest[0] != '\r' && rest[0] != '/' && rest[0] != '>' {
			continue // <pathfoo>
		}
		end := bytes.IndexByte(rest, '>')
		if end < 0 {
			return out, nil
		}
		tag := string(rest[:end])
		rest = rest[end:]
		d, ok := attr(tag, "d")
		if !ok {
			continue
		}
		bb, ok, err := pathBBox(d)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		p := Path{X0: bb[0], Y0: bb[1], X1: bb[2], Y1: bb[3]}
		if f, ok := attr(tag, "fill"); ok {
			p.R, p.G, p.B = parseHexColor(f)
		}
		if t, ok := attr(tag, "transform"); ok {
			if dx, dy, ok := parseTranslate(t); ok {
				p.X0 += dx
				p.X1 += dx
				p.Y0 += dy
				p.Y1 += dy
			}
		}
		if len(out) >= svgPathsLimit {
			return nil, errors.New("svg: more paths than the limit")
		}
		out = append(out, p)
	}
}

// attr returns the value of name="..." in a tag body, matching the whole
// attribute name.
func attr(tag, name string) (string, bool) {
	key := name + `="`
	from := 0
	for {
		i := strings.Index(tag[from:], key)
		if i < 0 {
			return "", false
		}
		i += from
		if i == 0 || tag[i-1] == ' ' || tag[i-1] == '\n' || tag[i-1] == '\t' || tag[i-1] == '\r' {
			s := tag[i+len(key):]
			j := strings.IndexByte(s, '"')
			if j < 0 {
				return "", false
			}
			return s[:j], true
		}
		from = i + 1
	}
}

func parseHexColor(s string) (r, g, b uint8) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return 0, 0, 0
	}
	// Six characters cannot overflow 32 bits, and a syntax error leaves v at 0:
	// an unreadable colour is black.
	v, _ := strconv.ParseUint(s, 16, 32)
	return uint8(v >> 16), uint8(v >> 8), uint8(v)
}

func parseTranslate(s string) (dx, dy float64, ok bool) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "translate(") || !strings.HasSuffix(s, ")") {
		return 0, 0, false
	}
	inner := s[len("translate(") : len(s)-1]
	a, i, ok1 := scanNumber(inner, 0)
	if !ok1 {
		return 0, 0, false
	}
	b, _, ok2 := scanNumber(inner, i)
	if !ok2 {
		b = 0
	}
	return a, b, true
}

// scanNumber reads one SVG number at or after i (skipping separators).
func scanNumber(s string, i int) (float64, int, bool) {
	for i < len(s) && (s[i] == ' ' || s[i] == ',' || s[i] == '\n' || s[i] == '\t' || s[i] == '\r') {
		i++
	}
	start := i
	if i < len(s) && (s[i] == '-' || s[i] == '+') {
		i++
	}
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	}
	// No digit at all ("-", ".", "e5") is left to ParseFloat, which refuses it.
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '-' || s[j] == '+') {
			j++
		}
		k := j
		for k < len(s) && s[k] >= '0' && s[k] <= '9' {
			k++
		}
		if k > j {
			i = k
		}
	}
	v, err := strconv.ParseFloat(s[start:i], 64)
	if err != nil || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, start, false
	}
	return v, i, true
}

// argCount is the number of numbers each path command takes.
var argCount = map[byte]int{'M': 2, 'L': 2, 'H': 1, 'V': 1, 'C': 6, 'S': 4, 'Q': 4, 'T': 2, 'A': 7, 'Z': 0}

// pathBBox is the bounding box [x0 y0 x1 y1] of every coordinate of a path
// data string, control points included. ok is false when it holds none.
func pathBBox(d string) ([4]float64, bool, error) {
	bb := [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	add := func(x, y float64) {
		bb[0], bb[1] = math.Min(bb[0], x), math.Min(bb[1], y)
		bb[2], bb[3] = math.Max(bb[2], x), math.Max(bb[3], y)
	}
	var cx, cy, sx, sy float64
	var cmd byte
	i := 0
	for {
		for i < len(d) && (d[i] == ' ' || d[i] == ',' || d[i] == '\n' || d[i] == '\t' || d[i] == '\r') {
			i++
		}
		if i >= len(d) {
			break
		}
		c := d[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			up := c &^ 0x20
			if _, ok := argCount[up]; !ok {
				return bb, false, fmt.Errorf("svg: unknown path command %q", c)
			}
			cmd = c
			i++
			if up == 'Z' {
				cx, cy = sx, sy
				cmd = 0
			}
			continue
		}
		if cmd == 0 {
			return bb, false, errors.New("svg: coordinates before a command")
		}
		up := cmd &^ 0x20
		rel := cmd >= 'a'
		n := argCount[up]
		var a [7]float64
		for k := 0; k < n; k++ {
			v, j, ok := scanNumber(d, i)
			if !ok {
				return bb, false, fmt.Errorf("svg: bad number near offset %d", j)
			}
			a[k], i = v, j
		}
		ox, oy := 0.0, 0.0
		if rel {
			ox, oy = cx, cy
		}
		switch up {
		case 'M', 'L', 'T':
			cx, cy = a[0]+ox, a[1]+oy
			add(cx, cy)
			if up == 'M' {
				sx, sy = cx, cy
				cmd = 'L' | (cmd & 0x20)
			}
		case 'H':
			cx = a[0] + ox
			add(cx, cy)
		case 'V':
			cy = a[0] + oy
			add(cx, cy)
		case 'C':
			add(a[0]+ox, a[1]+oy)
			add(a[2]+ox, a[3]+oy)
			cx, cy = a[4]+ox, a[5]+oy
			add(cx, cy)
		case 'S', 'Q':
			add(a[0]+ox, a[1]+oy)
			cx, cy = a[2]+ox, a[3]+oy
			add(cx, cy)
		case 'A':
			cx, cy = a[5]+ox, a[6]+oy
			add(cx, cy)
		}
	}
	if math.IsInf(bb[0], 1) {
		return bb, false, nil
	}
	return bb, true, nil
}
