package bench

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func sampleResults() *Results {
	run := func(v, fam string, bytes int64, psnr, vmaf float64) Run {
		return Run{Clip: "c1", Class: "screen", Variant: v, Family: fam, Frames: 3, Bytes: bytes, PSNR: psnr, VMAF: vmaf, Load1: 1}
	}
	enc := run("x264 crf23", "x264", 1000, 40, 90)
	enc.EncodeWallS = 1.5
	hi := run("x264 crf40", "x264", 100, 30, 50)
	vec := run("vtracer default", "vtracer", 500, 35, 70)
	vec.VectoriseWallS = 30
	vec.PathsMean = 100
	vec.Churn = &ChurnSummary{Pairs: 2, Churn: 0.25}
	return &Results{
		Schema: SchemaVersion, Tool: "vtest", Frames: 3, Started: time.Unix(0, 0), Finished: time.Unix(60, 0),
		Machine: Machine{Hostname: "fractal", OS: "linux", Arch: "amd64", CPUs: 32, LoadStart: 2, LoadEnd: 2, MaxLoad: 8, Note: "taskset -c 9"},
		Tools:   map[string]string{"vtracer": "visioncortex VTracer 0.6.5"},
		Clips:   []ClipInfo{{Name: "c1", Class: "screen", Width: 4, Height: 2, FPS: 30}},
		Runs:    []Run{run("png", "png", 5000, PSNRInf, 100), enc, hi, vec},
	}
}

func TestRender(t *testing.T) {
	var b bytes.Buffer
	if err := Render(&b, sampleResults()); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{"fractal", "taskset -c 9", "VTracer 0.6.5", "c1", "screen", "vtracer default", "x264 crf23", "est.", "0.25"} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "estimated") && !strings.Contains(out, "interpolat") {
		t.Error("report does not say what is estimated")
	}
}

func TestParseResults(t *testing.T) {
	js, _ := json.Marshal(sampleResults())
	if _, err := ParseResults(js); err != nil {
		t.Fatal(err)
	}
	bad := sampleResults()
	bad.Schema = 99
	js, _ = json.Marshal(bad)
	if _, err := ParseResults(js); err == nil {
		t.Error("wrong schema accepted")
	}
	bad = sampleResults()
	bad.Runs = nil
	js, _ = json.Marshal(bad)
	if _, err := ParseResults(js); err == nil {
		t.Error("no runs accepted")
	}
	bad = sampleResults()
	bad.Runs[0].Frames = 0
	js, _ = json.Marshal(bad)
	if _, err := ParseResults(js); err == nil {
		t.Error("zero frames accepted")
	}
	if _, err := ParseResults([]byte("{")); err == nil {
		t.Error("garbage accepted")
	}
}

func TestEmbeddedManifests(t *testing.T) {
	clips, err := Manifest()
	if err != nil {
		t.Fatal(err)
	}
	classes := map[string]bool{}
	for _, c := range clips {
		classes[c.Class] = true
		if !strings.HasPrefix(c.URL, "https://") {
			t.Errorf("%s: %s", c.Name, c.URL)
		}
	}
	for _, want := range []string{"natural", "screen", "cartoon", "anime"} {
		if !classes[want] {
			t.Errorf("no %s clip", want)
		}
	}
	pins, err := ToolPins()
	if err != nil || len(pins) < 2 {
		t.Fatalf("%v %v", err, pins)
	}
}

func TestParseManifestRefusals(t *testing.T) {
	for _, s := range []string{
		`[]`, `{`,
		`[{"name":"","class":"screen","url":"https://x/a.y4m","fps":30}]`,
		`[{"name":"a","class":"screen","url":"http://x/a.y4m","fps":30}]`,
		`[{"name":"a","class":"screen","url":"https://x/a.y4m","fps":0}]`,
		`[{"name":"a","class":"","url":"https://x/a.y4m","fps":30}]`,
		`[{"name":"a/b","class":"screen","url":"https://x/a.y4m","fps":30}]`,
	} {
		if _, err := ParseManifest([]byte(s)); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}
