package bench

import (
	"math"
	"testing"
)

func TestParsePSNR(t *testing.T) {
	log := "[Parsed_psnr_2 @ 0x1] PSNR y:30 u:31 v:32 average:30.456 min:29 max:31\n"
	if v, err := ParsePSNR(log); err != nil || v != 30.456 {
		t.Fatalf("%v %v", v, err)
	}
	if v, _ := ParsePSNR("PSNR average:inf min:inf"); v != PSNRInf {
		t.Fatalf("inf -> %v", v)
	}
	if _, err := ParsePSNR("nothing"); err == nil {
		t.Fatal("no summary accepted")
	}
}

func TestParseVMAF(t *testing.T) {
	if v, err := ParseVMAF("[libvmaf @ 0x1] VMAF score: 93.250000\n"); err != nil || v != 93.25 {
		t.Fatalf("%v %v", v, err)
	}
	if _, err := ParseVMAF("VMAF score: x"); err == nil {
		t.Fatal("garbage accepted")
	}
}

func FuzzParseQuality(f *testing.F) {
	f.Add("PSNR average:30.1 VMAF score: 91.2")
	f.Add("average:inf")
	f.Fuzz(func(t *testing.T, s string) {
		if v, err := ParsePSNR(s); err == nil && math.IsNaN(v) {
			t.Fatal("NaN PSNR")
		}
		if v, err := ParseVMAF(s); err == nil && math.IsNaN(v) {
			t.Fatal("NaN VMAF")
		}
	})
}

func TestLoadParsers(t *testing.T) {
	if v, err := ParseProcLoadavg("2.97 1.94 1.41 5/3246 629059\n"); err != nil || v != 2.97 {
		t.Fatalf("%v %v", v, err)
	}
	if v, err := ParseSysctlLoadavg("{ 76.09 41.78 25.36 }\n"); err != nil || v != 76.09 {
		t.Fatalf("%v %v", v, err)
	}
	for _, s := range []string{"", "1,85 1,29 1,16", "-1 0 0", "NaN 0 0"} {
		if _, err := ParseProcLoadavg(s); err == nil {
			t.Errorf("proc accepted %q", s)
		}
	}
	if _, err := ParseSysctlLoadavg("{ }"); err == nil {
		t.Error("sysctl accepted an empty list")
	}
	if _, err := SystemLoad(); err != nil {
		t.Skipf("no load source here: %v", err)
	}
}

func TestParseVersionLine(t *testing.T) {
	if got := ParseVersionLine("\n  visioncortex VTracer 0.6.5 \nmore"); got != "visioncortex VTracer 0.6.5" {
		t.Fatal(got)
	}
	long := make([]byte, 500)
	for i := range long {
		long[i] = 'a'
	}
	if len(ParseVersionLine(string(long))) != 200 || ParseVersionLine("") != "" {
		t.Fatal("limits")
	}
}
