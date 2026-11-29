package bench

import (
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
)

var codecFamilies = []struct{ Family, Label string }{
	{"x264", "x264"}, {"x265", "x265"}, {"svtav1", "SVT-AV1"}, {"vp9", "VP9"},
}

// Render writes the Markdown report of a results file. Every number is marked
// as measured (read from a run) or estimated (interpolated between two
// measured points of a codec), and the header says on what machine, under what
// load and with which tool versions it was taken.
func Render(w io.Writer, r *Results) error {
	var b strings.Builder
	b.WriteString("# Vector video against codecs: results\n\n")
	renderHeader(&b, r)
	b.WriteString("How to read the tables. **measured**: the number comes from one run. ")
	b.WriteString("**est.**: size a codec needs for the same quality, interpolated (log of the size, linear in quality) between the two measured settings that bracket it. ")
	b.WriteString("**<=**: the codec's cheapest measured setting is already above the vector result's quality, so the codec needs at most that much (the ratio is then a lower bound, printed with `>=`). ")
	b.WriteString("**n/a**: no measured setting of the codec reaches that quality. ")
	b.WriteString("Sizes are per frame; the vector size is the SVG text, plain and gzip-compressed (a compressed codec stream does not shrink under gzip).\n\n")

	byClip := map[string][]Run{}
	var order []string
	for _, run := range r.Runs {
		if _, ok := byClip[run.Clip]; !ok {
			order = append(order, run.Clip)
		}
		byClip[run.Clip] = append(byClip[run.Clip], run)
	}
	info := map[string]ClipInfo{}
	for _, c := range r.Clips {
		info[c.Name] = c
	}
	classRatios := map[string][]float64{}
	for _, name := range order {
		runs := byClip[name]
		ci := info[name]
		fmt.Fprintf(&b, "## %s (%s", name, runs[0].Class)
		if ci.Width > 0 {
			fmt.Fprintf(&b, ", %dx%d", ci.Width, ci.Height)
		}
		fmt.Fprintf(&b, ", %d frames)\n\n", runs[0].Frames)
		renderRuns(&b, runs, ci.FPS)
		renderMatched(&b, runs, classRatios)
	}
	renderClassSummary(&b, classRatios)
	_, err := io.WriteString(w, b.String())
	return err
}

func renderHeader(b *strings.Builder, r *Results) {
	m := r.Machine
	fmt.Fprintf(b, "Run: %s to %s, vectorbench %s, %d frames per clip.\n\n", r.Started.Format("2006-01-02 15:04 MST"), r.Finished.Format("15:04 MST"), r.Tool, r.Frames)
	fmt.Fprintf(b, "Machine: %s, %s/%s, %d CPUs, one-minute load %.2f at start and %.2f at end (limit %.1f).", m.Hostname, m.OS, m.Arch, m.CPUs, m.LoadStart, m.LoadEnd, m.MaxLoad)
	if m.Note != "" {
		fmt.Fprintf(b, " %s.", m.Note)
	}
	if m.LoadWaiver != "" {
		fmt.Fprintf(b, " **Load waiver: %s. Treat the timings accordingly.**", m.LoadWaiver)
	}
	b.WriteString("\n\nTools:\n\n")
	keys := make([]string, 0, len(r.Tools))
	for k := range r.Tools {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(b, "- %s: `%s`\n", k, r.Tools[k])
	}
	b.WriteString("\n")
}

func renderRuns(b *strings.Builder, runs []Run, fps float64) {
	b.WriteString("All rows are measured.\n\n")
	b.WriteString("| variant | bytes/frame | kbit/s | gzip bytes/frame | PSNR dB | VMAF | encode s | vectorise s/frame | paths/frame | churn | unmatched area |\n")
	b.WriteString("|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, r := range runs {
		bpf := float64(r.Bytes) / float64(r.Frames)
		kbit := ""
		if fps > 0 {
			kbit = fmt.Sprintf("%.0f", float64(r.Bytes)*8/1000/(float64(r.Frames)/fps))
		}
		gz, enc, vec, paths, churn, area := "", "", "", "", "", ""
		if r.Vector() {
			gz = fmt.Sprintf("%.0f", float64(r.GzipBytes)/float64(r.Frames))
			vec = fmt.Sprintf("%.2f", r.VectoriseWallS/float64(r.Frames))
			paths = fmt.Sprintf("%.0f", r.PathsMean)
			if r.Churn != nil {
				churn = fmt.Sprintf("%.2f", r.Churn.Churn)
				area = fmt.Sprintf("%.2f", r.Churn.AreaUnmatched)
			}
		} else if r.EncodeWallS > 0 {
			enc = fmt.Sprintf("%.1f", r.EncodeWallS)
		}
		psnr := fmt.Sprintf("%.2f", r.PSNR)
		if r.PSNR >= PSNRInf-1 {
			psnr = "inf"
		}
		fmt.Fprintf(b, "| %s | %.0f | %s | %s | %s | %.1f | %s | %s | %s | %s | %s |\n", r.Variant, bpf, kbit, gz, psnr, r.VMAF, enc, vec, paths, churn, area)
	}
	b.WriteString("\n")
}

// renderMatched prints, for each vector variant, what each codec needs for the
// same VMAF and the same PSNR. It appends the best-codec ratios to classRatios.
func renderMatched(b *strings.Builder, runs []Run, classRatios map[string][]float64) {
	var vecs []Run
	for _, r := range runs {
		if r.Vector() {
			vecs = append(vecs, r)
		}
	}
	if len(vecs) == 0 {
		return
	}
	for _, metric := range []string{"VMAF", "PSNR"} {
		fmt.Fprintf(b, "Matched %s: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).\n\n", metric)
		b.WriteString("| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |\n")
		b.WriteString("|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|\n")
		for _, v := range vecs {
			q := v.VMAF
			if metric == "PSNR" {
				q = v.PSNR
			}
			n := float64(v.Frames)
			vb, gb := float64(v.Bytes)/n, float64(v.GzipBytes)/n
			var cells []string
			best := Matched{Kind: MatchUnreachable}
			for _, cf := range codecFamilies {
				var rd []RDPoint
				for _, r := range runs {
					if r.Family != cf.Family {
						continue
					}
					rq := r.VMAF
					if metric == "PSNR" {
						rq = r.PSNR
					}
					rd = append(rd, RDPoint{Label: r.Variant, Bytes: r.Bytes, Q: rq})
				}
				m := MatchedBytes(rd, q)
				cells = append(cells, fmtMatched(m, n))
				if m.Kind != MatchUnreachable && (best.Kind == MatchUnreachable || m.Bytes < best.Bytes) {
					best = m
				}
			}
			ratio, gratio := "n/a", "n/a"
			if best.Kind != MatchUnreachable && best.Bytes > 0 {
				prefix := "~"
				if best.Kind == MatchUpperBound {
					prefix = ">="
				}
				ratio = fmt.Sprintf("%s%.0fx", prefix, vb*n/best.Bytes)
				gratio = fmt.Sprintf("%s%.0fx", prefix, gb*n/best.Bytes)
				if metric == "VMAF" {
					classRatios[v.Class] = append(classRatios[v.Class], vb*n/best.Bytes)
				}
			}
			fmt.Fprintf(b, "| %s | %.2f | %.0f | %.0f | %s | %s |\n", v.Variant, q, vb, gb, strings.Join(cells, " | "), ratio+" | "+gratio)
		}
		b.WriteString("\n")
	}
}

func fmtMatched(m Matched, frames float64) string {
	switch m.Kind {
	case MatchEstimated:
		return fmt.Sprintf("%.0f (est.)", m.Bytes/frames)
	case MatchUpperBound:
		return fmt.Sprintf("<= %.0f", m.Bytes/frames)
	}
	return "n/a"
}

func renderClassSummary(b *strings.Builder, classRatios map[string][]float64) {
	if len(classRatios) == 0 {
		return
	}
	b.WriteString("## Summary by content class\n\n")
	b.WriteString("Size of the vectorisation divided by the size of the best codec at the same VMAF (plain SVG; estimated or lower-bound ratios, see the tables above), over every clip and VTracer variant of the class: smallest, median, largest.\n\n")
	b.WriteString("| class | comparisons | smallest | median | largest |\n|---|---:|---:|---:|---:|\n")
	classes := make([]string, 0, len(classRatios))
	for c := range classRatios {
		classes = append(classes, c)
	}
	sort.Strings(classes)
	for _, c := range classes {
		v := append([]float64(nil), classRatios[c]...)
		sort.Float64s(v)
		med := v[len(v)/2]
		if len(v)%2 == 0 {
			med = (v[len(v)/2-1] + v[len(v)/2]) / 2
		}
		fmt.Fprintf(b, "| %s | %d | %.0fx | %.0fx | %.0fx |\n", c, len(v), math.Round(v[0]), math.Round(med), math.Round(v[len(v)-1]))
	}
	b.WriteString("\n")
}
