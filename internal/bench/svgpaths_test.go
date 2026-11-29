package bench

import (
	"math"
	"strings"
	"testing"
)

const sampleSVG = `<?xml version="1.0" encoding="UTF-8"?>
<svg version="1.1" xmlns="http://www.w3.org/2000/svg" width="8" height="6">
<path d="M0 0 C1 0 2 0 8 0 L8 6 L0 6 Z " fill="#ff0000" transform="translate(0,0)"/>
<path d="M0 0 L2 0 L2 2 L0 2 Z " fill="#0a0b0c" transform="translate(3,1)"/>
<pathology d="M0 0 L9 9"/>
<path fill="#000000"/>
</svg>`

func TestParsePaths(t *testing.T) {
	ps, err := ParsePaths([]byte(sampleSVG))
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) != 2 {
		t.Fatalf("%d paths: %+v", len(ps), ps)
	}
	a, b := ps[0], ps[1]
	if a.R != 255 || a.G != 0 || a.X0 != 0 || a.X1 != 8 || a.Y1 != 6 {
		t.Fatalf("%+v", a)
	}
	if b.R != 10 || b.G != 11 || b.B != 12 || b.X0 != 3 || b.X1 != 5 || b.Y0 != 1 || b.Y1 != 3 {
		t.Fatalf("%+v", b)
	}
	if a.Area() != 48 || a.CX() != 4 || a.CY() != 3 {
		t.Fatal("geometry")
	}
}

func TestPathBBoxCommands(t *testing.T) {
	cases := []struct {
		d    string
		want [4]float64
	}{
		{"M1 2 L3 4", [4]float64{1, 2, 3, 4}},
		{"m1 2 l2 2", [4]float64{1, 2, 3, 4}},
		{"M0,0 H5 V7", [4]float64{0, 0, 5, 7}},
		{"M0 0 h5 v-7", [4]float64{0, -7, 5, 0}},
		{"M0 0 1 1 2 0", [4]float64{0, 0, 2, 1}},             // implicit lineto
		{"M0 0 Q1 5 2 0", [4]float64{0, 0, 2, 5}},            // control point counts
		{"M0 0 A1 1 0 0 1 4 4", [4]float64{0, 0, 4, 4}},      // arc: endpoint
		{"M-1.5e1 .5-2 0", [4]float64{-15, 0, -2, 0.5}},      // exponent, leading dot, packed sign
		{"M0 0 Z L2 2", [4]float64{0, 0, 2, 2}},              // Z returns to the start
		{"M5 5 c1 1 2 2 3 3 z m1 1", [4]float64{5, 5, 8, 8}}, // relative after close
	}
	for _, c := range cases {
		got, ok, err := pathBBox(c.d)
		if err != nil || !ok || got != c.want {
			t.Errorf("%q: %v ok=%v err=%v, want %v", c.d, got, ok, err, c.want)
		}
	}
	if _, ok, err := pathBBox("Z"); ok || err != nil {
		t.Error("Z alone has no box and is not an error")
	}
	for _, bad := range []string{"M0 x", "5 5", "M0 0 L1", "M0 0 K1 1", "M0 0 L1e999 0"} {
		if _, _, err := pathBBox(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestParsePathsLimits(t *testing.T) {
	if _, err := ParsePaths([]byte(`<path d="M0 0 L1 x"/>`)); err == nil {
		t.Error("bad d accepted")
	}
	ps, err := ParsePaths([]byte(`<path d="M0 0 L1 1" fill="#abc" transform="rotate(3)"/><path d="M0 0 L1 1" fill="zzz"/><path d="M0 0 L1 1" xfill="#fff"/>`))
	if err != nil || len(ps) != 3 {
		t.Fatalf("%v %d", err, len(ps))
	}
	if ps[0].R != 0xaa || ps[0].G != 0xbb || ps[0].B != 0xcc {
		t.Errorf("short colour: %+v", ps[0])
	}
	if ps[1].R != 0 || ps[2].R != 0 {
		t.Errorf("bad or foreign fill must be black: %+v %+v", ps[1], ps[2])
	}
	if got, _ := ParsePaths([]byte(`<path d="M0 0 L1 1"`)); len(got) != 0 {
		t.Error("unterminated tag read")
	}
	if dx, dy, ok := parseTranslate("translate(4)"); !ok || dx != 4 || dy != 0 {
		t.Error("one-argument translate")
	}
	if _, _, ok := parseTranslate("translate(x)"); ok {
		t.Error("garbage translate")
	}
}

func FuzzParsePaths(f *testing.F) {
	f.Add([]byte(sampleSVG))
	f.Add([]byte(`<path d="M0 0 C1 2 3 4 5 6 Z" fill="#123456" transform="translate(1,2)"/>`))
	f.Add([]byte(`<path d="m-.5.5-1e-3 1E2"`))
	f.Fuzz(func(t *testing.T, b []byte) {
		ps, err := ParsePaths(b)
		if err != nil {
			return
		}
		for _, p := range ps {
			if math.IsNaN(p.X0) || math.IsNaN(p.Y1) || p.X0 > p.X1 || p.Y0 > p.Y1 {
				t.Fatalf("bad box %+v from %q", p, b)
			}
		}
		// What the parser accepts the matcher must accept: no panic.
		MatchPaths(ps, ps)
	})
}

func TestParsePathsBoundsOnHugeInput(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 1000; i++ {
		sb.WriteString(`<path d="M0 0 L1 1"/>`)
	}
	ps, err := ParsePaths([]byte(sb.String()))
	if err != nil || len(ps) != 1000 {
		t.Fatalf("%v %d", err, len(ps))
	}
}
