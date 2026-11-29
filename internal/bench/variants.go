package bench

// Variant is one encoder setting or VTracer preset.
type Variant struct {
	Label  string
	Family string // x264, x265, svtav1, vp9, vtracer
	Args   []string
	Ext    string // container of an encoder's output
}

// Vector reports whether the variant is a vectorisation.
func (v Variant) Vector() bool { return v.Family == "vtracer" }

// DefaultVariants are the settings of the 2026 study (rapport.md section 5),
// plus extra CRF points so that every VTracer result is bracketed by measured
// points of each codec on the rate-quality curve: matched-quality sizes are
// then interpolated between two measurements, not extrapolated.
func DefaultVariants() []Variant {
	x264 := func(crf string) Variant {
		return Variant{"x264 crf" + crf, "x264", []string{"-c:v", "libx264", "-preset", "slow", "-crf", crf}, "mp4"}
	}
	x265 := func(crf string) Variant {
		return Variant{"x265 crf" + crf, "x265", []string{"-c:v", "libx265", "-preset", "slow", "-crf", crf}, "mp4"}
	}
	av1 := func(crf string) Variant {
		return Variant{"svtav1 crf" + crf, "svtav1", []string{"-c:v", "libsvtav1", "-preset", "4", "-crf", crf}, "mkv"}
	}
	vp9 := func(crf string) Variant {
		return Variant{"vp9 crf" + crf, "vp9", []string{"-c:v", "libvpx-vp9", "-b:v", "0", "-crf", crf, "-row-mt", "1"}, "webm"}
	}
	return []Variant{
		x264("18"), x264("23"), x264("30"), x264("40"), x264("51"),
		x265("23"), x265("30"), x265("40"), x265("51"),
		av1("30"), av1("45"), av1("60"), av1("63"),
		vp9("32"), vp9("50"), vp9("63"),
		{"vtracer default", "vtracer", nil, "svg"},
		{"vtracer poster", "vtracer", []string{"--preset", "poster"}, "svg"},
		{"vtracer photo", "vtracer", []string{"--preset", "photo"}, "svg"},
		{"vtracer coarse", "vtracer", []string{"-f", "16", "-p", "4", "-g", "64"}, "svg"},
	}
}
