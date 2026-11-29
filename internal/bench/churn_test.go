package bench

import (
	"math"
	"testing"
)

func box(x0, y0, x1, y1 float64, r, g, b uint8) Path {
	return Path{R: r, G: g, B: b, X0: x0, Y0: y0, X1: x1, Y1: y1}
}

func TestMatchPathsIdenticalAndDisjoint(t *testing.T) {
	a := []Path{box(0, 0, 10, 10, 255, 0, 0), box(20, 20, 30, 30, 0, 255, 0), box(0, 0, 500, 400, 9, 9, 9)}
	c := MatchPaths(a, a)
	if c.Matched != 3 || c.Churn != 0 || c.AreaUnmatched != 0 || c.MeanShift != 0 || c.MeanColourDist != 0 {
		t.Fatalf("%+v", c)
	}
	b := []Path{box(100, 100, 110, 110, 255, 0, 0)}
	c = MatchPaths(a, b)
	if c.Matched != 0 || c.Churn != 1 || c.AreaUnmatched != 1 {
		t.Fatalf("%+v", c)
	}
	if c := MatchPaths(nil, nil); c.Churn != 0 || c.Matched != 0 {
		t.Fatalf("empty: %+v", c)
	}
	if c := MatchPaths(a, nil); c.Churn != 1 {
		t.Fatalf("one empty: %+v", c)
	}
}

func TestMatchPathsColourAndShift(t *testing.T) {
	prev := []Path{box(0, 0, 10, 10, 100, 100, 100)}
	// same box, colour moved by 10 (within tolerance), shifted by 1 px
	cur := []Path{box(1, 0, 11, 10, 106, 108, 100)}
	c := MatchPaths(prev, cur)
	if c.Matched != 1 || math.Abs(c.MeanColourDist-10) > 1e-9 || math.Abs(c.MeanShift-1) > 1e-9 {
		t.Fatalf("%+v", c)
	}
	// colour jump beyond the tolerance: same place, no match
	far := []Path{box(0, 0, 10, 10, 200, 100, 100)}
	if c := MatchPaths(prev, far); c.Matched != 0 {
		t.Fatalf("colour tolerance ignored: %+v", c)
	}
	// overlap below the IoU threshold: no match
	low := []Path{box(8, 0, 18, 10, 100, 100, 100)}
	if c := MatchPaths(prev, low); c.Matched != 0 {
		t.Fatalf("IoU threshold ignored: %+v", c)
	}
}

func TestMatchPathsOneToOne(t *testing.T) {
	prev := []Path{box(0, 0, 10, 10, 0, 0, 0), box(0, 0, 10, 10, 0, 0, 0)}
	cur := []Path{box(0, 0, 10, 10, 0, 0, 0)}
	c := MatchPaths(prev, cur)
	if c.Matched != 1 {
		t.Fatalf("a path matched twice: %+v", c)
	}
	if want := 1 - 2.0/3; math.Abs(c.Churn-want) > 1e-12 {
		t.Fatalf("churn %v want %v", c.Churn, want)
	}
}

func TestIoUDegenerate(t *testing.T) {
	p := box(1, 1, 1, 1, 0, 0, 0)
	if IoU(p, p) != 1 {
		t.Error("coinciding points")
	}
	if IoU(p, box(2, 2, 2, 2, 0, 0, 0)) != 0 {
		t.Error("distinct points")
	}
}

func TestHugeBoxIsIndexedBounded(t *testing.T) {
	big := box(0, 0, 1e7, 1e7, 1, 2, 3)
	if n := len(cells(big)); n != 5 {
		t.Fatalf("%d cells", n)
	}
	if c := MatchPaths([]Path{big}, []Path{big}); c.Matched != 1 {
		t.Fatalf("%+v", c)
	}
}

func TestSummarise(t *testing.T) {
	s := Summarise([]Churn{{Churn: 0.2, AreaUnmatched: 0.1, MeanShift: 2}, {Churn: 0.4, AreaUnmatched: 0.3, MeanShift: 4}})
	if s.Pairs != 2 || math.Abs(s.Churn-0.3) > 1e-12 || math.Abs(s.AreaUnmatched-0.2) > 1e-12 || s.MeanShift != 3 {
		t.Fatalf("%+v", s)
	}
	if Summarise(nil).Pairs != 0 {
		t.Fatal("empty")
	}
}

// A box read from an SVG can carry NaN, an infinity or a coordinate beyond int:
// cells must neither panic (makeslice) nor enumerate a huge range. Found by
// FuzzParsePaths in CI.
func TestMatchPathsNonFiniteBoxes(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	boxes := []Path{
		box(nan, 0, 10, 10, 1, 2, 3),
		box(0, 0, inf, 10, 1, 2, 3),
		box(-inf, -inf, inf, inf, 1, 2, 3),
		box(0, 0, 1e300, 1e300, 1, 2, 3),
		box(nan, nan, nan, nan, 1, 2, 3),
		box(10, 10, 0, 0, 1, 2, 3),
	}
	for i, a := range boxes {
		for j, b := range boxes {
			c := MatchPaths([]Path{a}, []Path{b})
			if c.Prev != 1 || c.Cur != 1 || c.Matched > 1 {
				t.Errorf("%d,%d: %+v", i, j, c)
			}
		}
	}
}
