package bench

import (
	"math"
	"sort"
)

// Matching parameters of the flicker proxy. A path of frame t is the "same"
// path as one of frame t+1 when their fill colours are within ColourTol (RGB
// Euclidean distance) and their bounding boxes overlap with an IoU of at
// least MinIoU. The thresholds are stated, not tuned: the proxy is a measure of
// segmentation stability, not of perceived flicker.
const (
	ColourTol = 32.0
	MinIoU    = 0.5
	cellSize  = 64.0
)

// Churn is the change between two consecutive frames' paths.
type Churn struct {
	Prev, Cur, Matched int
	// Dice churn: 1 - 2*Matched/(Prev+Cur). 0 = same segmentation, 1 = nothing
	// in common. Defined as 0 for two empty frames.
	Churn float64
	// AreaUnmatched is the share of the bounding-box area of both frames that
	// belongs to unmatched paths.
	AreaUnmatched float64
	// MeanColourDist and MeanShift are over the matched pairs: the RGB distance
	// and the displacement of the box centre, in pixels.
	MeanColourDist, MeanShift float64
}

type cellKey struct{ x, y int }

// MatchPaths pairs the paths of two consecutive frames greedily, largest
// first, each path of prev taking the free path of cur with the highest IoU
// among those within the colour tolerance.
func MatchPaths(prev, cur []Path) Churn {
	c := Churn{Prev: len(prev), Cur: len(cur)}
	grid := map[cellKey][]int{}
	for j, p := range cur {
		for _, k := range cells(p) {
			grid[k] = append(grid[k], j)
		}
	}
	order := make([]int, len(prev))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return prev[order[a]].Area() > prev[order[b]].Area() })
	taken := make([]bool, len(cur))
	matchedPrev := make([]bool, len(prev))
	var colSum, shiftSum float64
	var areaMatched float64
	for _, i := range order {
		p := prev[i]
		best, bestIoU := -1, MinIoU
		seen := map[int]bool{}
		for _, k := range cells(p) {
			for _, j := range grid[k] {
				if taken[j] || seen[j] {
					continue
				}
				seen[j] = true
				if colourDist(p, cur[j]) > ColourTol {
					continue
				}
				if iou := IoU(p, cur[j]); iou >= bestIoU {
					best, bestIoU = j, iou
				}
			}
		}
		if best < 0 {
			continue
		}
		taken[best] = true
		matchedPrev[i] = true
		c.Matched++
		colSum += colourDist(p, cur[best])
		shiftSum += math.Hypot(p.CX()-cur[best].CX(), p.CY()-cur[best].CY())
		areaMatched += p.Area() + cur[best].Area()
	}
	if n := c.Prev + c.Cur; n > 0 {
		c.Churn = 1 - 2*float64(c.Matched)/float64(n)
	}
	var total float64
	for _, p := range prev {
		total += p.Area()
	}
	for _, p := range cur {
		total += p.Area()
	}
	if total > 0 {
		c.AreaUnmatched = 1 - areaMatched/total
		if c.AreaUnmatched < 0 {
			c.AreaUnmatched = 0
		}
	}
	if c.Matched > 0 {
		c.MeanColourDist = colSum / float64(c.Matched)
		c.MeanShift = shiftSum / float64(c.Matched)
	}
	return c
}

// IoU is the intersection over union of two bounding boxes (0 when either is
// empty).
func IoU(a, b Path) float64 {
	w := math.Min(a.X1, b.X1) - math.Max(a.X0, b.X0)
	h := math.Min(a.Y1, b.Y1) - math.Max(a.Y0, b.Y0)
	if w < 0 || h < 0 {
		return 0
	}
	inter := w * h
	union := a.Area() + b.Area() - inter
	if union <= 0 {
		// Two degenerate boxes: equal when they coincide.
		if a.X0 == b.X0 && a.X1 == b.X1 && a.Y0 == b.Y0 && a.Y1 == b.Y1 {
			return 1
		}
		return 0
	}
	return inter / union
}

func colourDist(a, b Path) float64 {
	dr, dg, db := float64(a.R)-float64(b.R), float64(a.G)-float64(b.G), float64(a.B)-float64(b.B)
	return math.Sqrt(dr*dr + dg*dg + db*db)
}

// cells lists the grid cells a box touches, bounded so that a page-sized box
// does not enumerate millions of cells: boxes larger than 32x32 cells are
// indexed by their four corners and their centre only, which is enough to find
// any box of IoU >= 0.5 with them.
func cells(p Path) []cellKey {
	fx0, fy0 := math.Floor(p.X0/cellSize), math.Floor(p.Y0/cellSize)
	fx1, fy1 := math.Floor(p.X1/cellSize), math.Floor(p.Y1/cellSize)
	// A box from an untrusted SVG can carry NaN, an infinity or a coordinate
	// beyond int: it is indexed by its corners, from clamped values, and the
	// span test is written so that NaN takes that branch.
	if !(fx1-fx0 < 32 && fy1-fy0 < 32) {
		cx, cy := clampCell(math.Floor(p.CX()/cellSize)), clampCell(math.Floor(p.CY()/cellSize))
		x0, y0, x1, y1 := clampCell(fx0), clampCell(fy0), clampCell(fx1), clampCell(fy1)
		return []cellKey{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}, {cx, cy}}
	}
	x0, y0, x1, y1 := int(fx0), int(fy0), int(fx1), int(fy1)
	out := make([]cellKey, 0, (x1-x0+1)*(y1-y0+1))
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			out = append(out, cellKey{x, y})
		}
	}
	return out
}

// clampCell converts a floored coordinate to a cell index; NaN is cell 0 and
// values beyond +-1<<30 are clamped (also safe on 32-bit int).
func clampCell(f float64) int {
	switch {
	case f != f:
		return 0
	case f > 1<<30:
		return 1 << 30
	case f < -(1 << 30):
		return -(1 << 30)
	}
	return int(f)
}

// ChurnSummary is the mean of the consecutive-frame Churn values of a clip.
type ChurnSummary struct {
	Pairs          int     `json:"pairs"`
	Churn          float64 `json:"churn"`
	AreaUnmatched  float64 `json:"area_unmatched"`
	MeanColourDist float64 `json:"mean_colour_dist"`
	MeanShift      float64 `json:"mean_shift_px"`
}

// Summarise averages the per-pair values.
func Summarise(cs []Churn) ChurnSummary {
	s := ChurnSummary{Pairs: len(cs)}
	if len(cs) == 0 {
		return s
	}
	for _, c := range cs {
		s.Churn += c.Churn
		s.AreaUnmatched += c.AreaUnmatched
		s.MeanColourDist += c.MeanColourDist
		s.MeanShift += c.MeanShift
	}
	n := float64(len(cs))
	s.Churn /= n
	s.AreaUnmatched /= n
	s.MeanColourDist /= n
	s.MeanShift /= n
	return s
}
