// Package bench holds the measurement code of vectorbench: clip download with
// SHA-256 checks, the ffmpeg and VTracer drivers, the parsers of their
// output, the matched-quality interpolation and the report.
package bench

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Limits on what a y4m header may claim. A header comes from a server, so a
// hostile one must not make us allocate or request an absurd prefix.
const (
	MaxDimension  = 16384
	MaxHeaderLen  = 4096
	maxPrefixSize = int64(1) << 36 // 64 GiB: a refusal bound, not a target
)

// Y4M is what the header line of a YUV4MPEG2 stream says.
type Y4M struct {
	Width, Height int
	Chroma        string // "420", "422", "444", "mono", with optional "p10" style depth suffix
	FPSNum        int
	FPSDen        int
	HeaderLen     int // bytes of the header line, including the newline
}

// ParseY4MHeader reads the first line of a YUV4MPEG2 stream. data may hold
// more than the header; only the first line is read.
func ParseY4MHeader(data []byte) (Y4M, error) {
	nl := bytes.IndexByte(data, '\n')
	if nl < 0 {
		if len(data) >= MaxHeaderLen {
			return Y4M{}, errors.New("y4m: header line longer than the limit")
		}
		return Y4M{}, errors.New("y4m: no newline in the header")
	}
	if nl >= MaxHeaderLen {
		return Y4M{}, errors.New("y4m: header line longer than the limit")
	}
	h := Y4M{Chroma: "420", HeaderLen: nl + 1, FPSNum: 0, FPSDen: 1}
	fields := strings.Fields(string(data[:nl]))
	if len(fields) == 0 || fields[0] != "YUV4MPEG2" {
		return Y4M{}, errors.New("y4m: not a YUV4MPEG2 stream")
	}
	for _, f := range fields[1:] {
		if f == "" {
			continue
		}
		val := f[1:]
		switch f[0] {
		case 'W':
			n, err := strconv.Atoi(val)
			if err != nil || n <= 0 || n > MaxDimension {
				return Y4M{}, fmt.Errorf("y4m: bad width %q", val)
			}
			h.Width = n
		case 'H':
			n, err := strconv.Atoi(val)
			if err != nil || n <= 0 || n > MaxDimension {
				return Y4M{}, fmt.Errorf("y4m: bad height %q", val)
			}
			h.Height = n
		case 'C':
			h.Chroma = val
		case 'F':
			num, den, ok := strings.Cut(val, ":")
			a, e1 := strconv.Atoi(num)
			b, e2 := strconv.Atoi(den)
			if !ok || e1 != nil || e2 != nil || a < 0 || b <= 0 {
				return Y4M{}, fmt.Errorf("y4m: bad frame rate %q", val)
			}
			h.FPSNum, h.FPSDen = a, b
		}
	}
	if h.Width == 0 || h.Height == 0 {
		return Y4M{}, errors.New("y4m: no width or height")
	}
	if _, err := h.FrameBytes(); err != nil {
		return Y4M{}, err
	}
	return h, nil
}

// FrameBytes is the size of one frame's pixel data, without the FRAME marker.
func (h Y4M) FrameBytes() (int64, error) {
	c := h.Chroma
	depth := int64(1)
	// "p<digits>" at the end is a bit depth; the 'p' of "jpeg" or "paldv" is not.
	if i := strings.LastIndexByte(c, 'p'); i > 0 && i+1 < len(c) && c[i+1] >= '0' && c[i+1] <= '9' {
		bits, err := strconv.Atoi(c[i+1:])
		if err != nil || bits < 8 || bits > 16 {
			return 0, fmt.Errorf("y4m: bad bit depth in chroma %q", c)
		}
		if bits > 8 {
			depth = 2
		}
		c = c[:i]
	}
	if strings.HasSuffix(c, "alpha") {
		return 0, errors.New("y4m: alpha planes are not supported")
	}
	luma := int64(h.Width) * int64(h.Height)
	var chroma int64
	switch c {
	case "420", "420jpeg", "420mpeg2", "420paldv":
		chroma = 2 * ((int64(h.Width) + 1) / 2) * ((int64(h.Height) + 1) / 2)
	case "422":
		chroma = 2 * ((int64(h.Width) + 1) / 2) * int64(h.Height)
	case "444":
		chroma = 2 * luma
	case "mono":
		chroma = 0
	default:
		return 0, fmt.Errorf("y4m: unsupported chroma %q", h.Chroma)
	}
	return (luma + chroma) * depth, nil
}

// PrefixLen is the byte length of the header plus the first n frames, each
// with its "FRAME\n" marker (frame parameters are not supported: a marker with
// parameters makes the prefix longer and the check fails loudly).
func (h Y4M) PrefixLen(n int) (int64, error) {
	if n <= 0 {
		return 0, errors.New("y4m: frame count must be positive")
	}
	fb, err := h.FrameBytes()
	if err != nil {
		return 0, err
	}
	total := int64(h.HeaderLen) + int64(n)*(fb+6)
	if total <= 0 || total > maxPrefixSize {
		return 0, errors.New("y4m: prefix too large")
	}
	return total, nil
}

// FPS returns the frame rate as a float, 0 when the header gave none.
func (h Y4M) FPS() float64 {
	if h.FPSDen == 0 {
		return 0
	}
	return float64(h.FPSNum) / float64(h.FPSDen)
}
