package bench

import (
	"math"
	"testing"
)

func TestMatchedBytes(t *testing.T) {
	pts := []RDPoint{{"a", 1000, 90}, {"b", 100, 50}, {"c", 10000, 99}, {"lossless", 99999, PSNRInf}}
	// Midway in quality between (50,100) and (90,1000): geometric mean of the sizes.
	m := MatchedBytes(pts, 70)
	if m.Kind != MatchEstimated || math.Abs(m.Bytes-math.Sqrt(100*1000)) > 1e-6 {
		t.Fatalf("%+v", m)
	}
	if m := MatchedBytes(pts, 90); m.Kind != MatchEstimated || math.Abs(m.Bytes-1000) > 1e-6 {
		t.Fatalf("on a point: %+v", m)
	}
	if m := MatchedBytes(pts, 20); m.Kind != MatchUpperBound || m.Bytes != 100 {
		t.Fatalf("below the range: %+v", m)
	}
	if m := MatchedBytes(pts, 99.5); m.Kind != MatchUnreachable {
		t.Fatalf("above the range: %+v", m)
	}
	if m := MatchedBytes(nil, 50); m.Kind != MatchUnreachable {
		t.Fatalf("no points: %+v", m)
	}
	if m := MatchedBytes([]RDPoint{{"x", 5, 40}, {"y", 9, 40}}, 40); m.Kind != MatchEstimated {
		t.Fatalf("equal quality: %+v", m)
	}
	if m := MatchedBytes([]RDPoint{{"x", 5, 40}}, 40); m.Kind != MatchEstimated || m.Bytes != 5 {
		t.Fatalf("single point: %+v", m)
	}
}

func FuzzMatchedBytes(f *testing.F) {
	f.Add(10.0, 100.0, 20.0, 400.0, 15.0)
	f.Fuzz(func(t *testing.T, q1, b1, q2, b2, q float64) {
		m := MatchedBytes([]RDPoint{{"a", int64(b1), q1}, {"b", int64(b2), q2}}, q)
		if m.Kind == MatchEstimated && (math.IsNaN(m.Bytes) || m.Bytes < 0) {
			t.Fatalf("%+v", m)
		}
	})
}
