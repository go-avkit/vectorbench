package bench

import (
	"math"
	"sort"
)

// RDPoint is one measured rate-quality point of a codec: its size and the
// quality (PSNR in dB or VMAF) it reached.
type RDPoint struct {
	Label string
	Bytes int64
	Q     float64
}

// MatchKind says how a matched size was obtained. It is what the report
// prints next to the number, so a reader can tell a measurement from an
// estimate.
type MatchKind string

const (
	// MatchEstimated: log-linear interpolation between the two measured points
	// that bracket the target quality.
	MatchEstimated MatchKind = "est."
	// MatchUpperBound: the codec's cheapest measured setting is already better
	// than the target, so the matched size is at most this one.
	MatchUpperBound MatchKind = "<="
	// MatchUnreachable: no measured setting of the codec reaches the target.
	MatchUnreachable MatchKind = "n/a"
)

// Matched is a codec size at a target quality.
type Matched struct {
	Bytes float64
	Kind  MatchKind
}

// MatchedBytes gives the size a codec needs for quality q, by interpolating
// log(bytes) linearly in quality between the two measured points around q.
// Points at or above the lossless sentinel are ignored.
func MatchedBytes(points []RDPoint, q float64) Matched {
	var ps []RDPoint
	for _, p := range points {
		if p.Bytes > 0 && p.Q < PSNRInf-1 && !math.IsNaN(p.Q) {
			ps = append(ps, p)
		}
	}
	if len(ps) == 0 {
		return Matched{Kind: MatchUnreachable}
	}
	sort.SliceStable(ps, func(i, j int) bool { return ps[i].Q < ps[j].Q })
	if q < ps[0].Q {
		return Matched{Bytes: float64(ps[0].Bytes), Kind: MatchUpperBound}
	}
	last := ps[len(ps)-1]
	if q > last.Q {
		return Matched{Kind: MatchUnreachable}
	}
	for i := 1; i < len(ps); i++ {
		a, b := ps[i-1], ps[i]
		if q <= b.Q {
			if b.Q == a.Q {
				return Matched{Bytes: float64(b.Bytes), Kind: MatchEstimated}
			}
			t := (q - a.Q) / (b.Q - a.Q)
			lb := math.Log(float64(a.Bytes)) + t*(math.Log(float64(b.Bytes))-math.Log(float64(a.Bytes)))
			return Matched{Bytes: math.Exp(lb), Kind: MatchEstimated}
		}
	}
	return Matched{Bytes: float64(last.Bytes), Kind: MatchEstimated}
}
