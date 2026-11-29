package bench

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var fakeMu sync.Mutex

// fakeExec stands in for ffmpeg, vtracer and resvg: it writes the files the
// real programs would and prints the summaries the parsers read.
type fakeExec struct {
	calls  []string
	vtVer  string
	fail   string // substring of a command line that fails
	skip   string // substring of a command line that succeeds and writes nothing
	say    string // substring of a command line whose output is replaced by sayOut
	sayOut string
	badSVG bool // vtracer writes an SVG whose path data is malformed
}

func (f *fakeExec) Run(_ context.Context, name string, args ...string) (ExecResult, error) {
	line := name + " " + strings.Join(args, " ")
	fakeMu.Lock()
	f.calls = append(f.calls, line)
	fakeMu.Unlock()
	if f.fail != "" && strings.Contains(line, f.fail) {
		return ExecResult{}, errors.New("boom")
	}
	res := ExecResult{Wall: 2 * time.Second, CPU: time.Second}
	if f.skip != "" && strings.Contains(line, f.skip) {
		return res, nil
	}
	if f.say != "" && strings.Contains(line, f.say) {
		res.Out = f.sayOut
		return res, nil
	}
	switch {
	case strings.HasSuffix(name, "vtracer") && len(args) == 1:
		res.Out = f.vtVer + "\n"
	case strings.HasSuffix(name, "resvg") && len(args) == 1:
		res.Out = "0.50.0\n"
	case strings.HasSuffix(name, "resvg"):
		return res, os.WriteFile(args[1], []byte("png"), 0o644)
	case strings.HasSuffix(name, "vtracer"):
		frame := args[1]
		d := "M0 0 L10 0 L10 10 L0 10 Z"
		if strings.Contains(frame, "f_002") {
			d = "M0 0 L50 0 L50 50 L0 50 Z" // frame 2 differs: churn > 0
		}
		if f.badSVG {
			d = "M 1"
		}
		svg := fmt.Sprintf(`<svg><path d=%q fill="#ff0000"/><path d="M60 60 L70 70" fill="#00ff00"/></svg>`, d)
		return res, os.WriteFile(args[3], []byte(svg), 0o644)
	case len(args) == 1 && args[0] == "-version":
		res.Out = "ffmpeg version fake\nconfiguration: --enable-libvmaf\n"
	case contains(args, "-lavfi"):
		q := 30.0
		if strings.Contains(line, "svg_") {
			q = 20
		}
		res.Out = fmt.Sprintf("[psnr] PSNR average:%.2f\n[libvmaf] VMAF score: %.2f\n", q, q*2)
	case contains(args, "-pix_fmt") && strings.HasSuffix(args[len(args)-1], ".part.y4m"):
		return res, os.WriteFile(args[len(args)-1], []byte("y4m"), 0o644)
	case strings.HasSuffix(args[len(args)-1], "f_%03d.png"):
		dir := filepath.Dir(args[len(args)-1])
		for i := 1; i <= PinFrames; i++ {
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f_%03d.png", i)), []byte("p"), 0o644); err != nil {
				return res, err
			}
		}
	case args[len(args)-1] == "-": // a null sink writes nothing
	default: // an encode: the last argument is the output file
		res.Out = "x264 - core 164 r3191\n"
		return res, os.WriteFile(args[len(args)-1], bytes.Repeat([]byte("e"), 100), 0o644)
	}
	return res, nil
}

func testServer(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	b := []byte("YUV4MPEG2 W4 H2 F1:1 C420\n")
	for i := 0; i < PinFrames; i++ {
		b = append(b, "FRAME\n"...)
		b = append(b, make([]byte, 12)...)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "c.y4m", time.Time{}, bytes.NewReader(b))
	}))
	t.Cleanup(srv.Close)
	sum := sha256.Sum256(b)
	return srv, hex.EncodeToString(sum[:])
}

func testConfig(t *testing.T, fx *fakeExec, load float64) Config {
	srv, sum := testServer(t)
	pins, err := ToolPins()
	if err != nil {
		t.Fatal(err)
	}
	return Config{
		Work: t.TempDir(), Frames: 3, FFmpeg: "ffmpeg", VTracer: "vtracer", Resvg: "resvg",
		Clips: []Clip{{Name: "c1", Class: "screen", URL: srv.URL, FPS: 30, SHA256: sum}},
		Variant: []Variant{
			{"x264 crf23", "x264", []string{"-c:v", "libx264", "-crf", "23"}, "mp4"},
			{"vtracer default", "vtracer", nil, "svg"},
		},
		MaxLoad: 8, Version: "vtest", Exec: fx, Client: srv.Client(), Pins: pins,
		Load: func() (float64, error) { return load, nil },
		Now:  func() time.Time { return time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC) },
	}
}

func TestExecuteWithFakes(t *testing.T) {
	fx := &fakeExec{vtVer: "visioncortex VTracer 0.6.5"}
	cfg := testConfig(t, fx, 1.5)
	res, err := Execute(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if res.Machine.LoadStart != 1.5 || res.Machine.MaxLoad != 8 || res.Tools["vtracer"] != "visioncortex VTracer 0.6.5" || res.Tools["x264"] == "" {
		t.Fatalf("machine/tools: %+v %+v", res.Machine, res.Tools)
	}
	if len(res.Runs) != 3 || res.Clips[0].Width != 4 || res.Clips[0].SHA256 != cfg.Clips[0].SHA256 {
		t.Fatalf("%d runs, clip %+v", len(res.Runs), res.Clips)
	}
	png, enc, vec := res.Runs[0], res.Runs[1], res.Runs[2]
	if png.Family != "png" || png.Bytes != 3 || png.VMAF != 100 {
		t.Errorf("png: %+v", png)
	}
	if enc.Bytes != 100 || enc.EncodeWallS != 2 || enc.EncodeCPUS != 1 || enc.PSNR != 30 || enc.VMAF != 60 || enc.Load1 != 1.5 {
		t.Errorf("encode: %+v", enc)
	}
	if !vec.Vector() || vec.PathsMean != 2 || vec.PathsMin != 2 || vec.VectoriseWallS != 6 || vec.PSNR != 20 || vec.GzipBytes == 0 {
		t.Errorf("vector: %+v", vec)
	}
	// frames 1->2 change the red box (10x10 -> 50x50), 2->3 changes it back
	if vec.Churn == nil || vec.Churn.Pairs != 2 || vec.Churn.Churn <= 0 || vec.Churn.Churn >= 1 {
		t.Errorf("churn: %+v", vec.Churn)
	}
	if _, err := os.Stat(filepath.Join(cfg.Work, "results.json")); err != nil {
		t.Error(err)
	}
	// A second run reads every variant from the cache: no encoder, no vtracer.
	before := len(fx.calls)
	if _, err := Execute(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	for _, c := range fx.calls[before:] {
		if strings.Contains(c, "libx264") || strings.Contains(c, "--output") {
			t.Fatalf("not cached: %s", c)
		}
	}
	b, _ := os.ReadFile(filepath.Join(cfg.Work, "results.json"))
	if _, err := ParseResults(b); err != nil {
		t.Fatal(err)
	}
}

func TestExecuteRefusals(t *testing.T) {
	ctx := context.Background()
	t.Run("load above the limit", func(t *testing.T) {
		cfg := testConfig(t, &fakeExec{vtVer: "VTracer 0.6.5"}, 90)
		if _, err := Execute(ctx, cfg); err == nil || !strings.Contains(err.Error(), "above the limit") {
			t.Fatalf("%v", err)
		}
		cfg.LoadWaiver = "fractal unavailable"
		res, err := Execute(ctx, cfg)
		if err != nil || res.Machine.LoadWaiver != "fractal unavailable" {
			t.Fatalf("%v", err)
		}
	})
	t.Run("load unreadable", func(t *testing.T) {
		cfg := testConfig(t, &fakeExec{vtVer: "VTracer 0.6.5"}, 0)
		cfg.Load = func() (float64, error) { return 0, errors.New("no source") }
		if _, err := Execute(ctx, cfg); err == nil || !strings.Contains(err.Error(), "load average") {
			t.Fatalf("%v", err)
		}
	})
	t.Run("unpinned VTracer", func(t *testing.T) {
		cfg := testConfig(t, &fakeExec{vtVer: "visioncortex VTracer 0.5.0"}, 1)
		if _, err := Execute(ctx, cfg); err == nil || !strings.Contains(err.Error(), "pinned version") {
			t.Fatalf("%v", err)
		}
		cfg.AllowUnpinned = true
		res, err := Execute(ctx, cfg)
		if err != nil || res.Tools["vtracer_unpinned"] == "" {
			t.Fatalf("%v %v", err, res)
		}
	})
	t.Run("wrong clip hash", func(t *testing.T) {
		cfg := testConfig(t, &fakeExec{vtVer: vtProbe()}, 1)
		cfg.Clips[0].SHA256 = strings.Repeat("0", 64)
		if _, err := Execute(ctx, cfg); err == nil || !strings.Contains(err.Error(), "mismatch") {
			t.Fatalf("%v", err)
		}
		if fileExists(filepath.Join(cfg.Work, "c1", "prefix.y4m")) {
			t.Fatal("a clip that failed its pin was kept")
		}
	})
	t.Run("no hash pinned", func(t *testing.T) {
		cfg := testConfig(t, &fakeExec{vtVer: vtProbe()}, 1)
		cfg.Clips[0].SHA256 = ""
		if _, err := Execute(ctx, cfg); err == nil || !strings.Contains(err.Error(), "no pinned SHA-256") {
			t.Fatalf("%v", err)
		}
	})
	t.Run("frames out of range", func(t *testing.T) {
		cfg := testConfig(t, &fakeExec{vtVer: vtProbe()}, 1)
		for _, n := range []int{1, PinFrames + 1} {
			cfg.Frames = n
			if _, err := Execute(ctx, cfg); err == nil {
				t.Fatalf("frames %d accepted", n)
			}
		}
	})
	t.Run("a failing tool names the variant", func(t *testing.T) {
		cfg := testConfig(t, &fakeExec{vtVer: "VTracer 0.6.5", fail: "libx264"}, 1)
		if _, err := Execute(ctx, cfg); err == nil || !strings.Contains(err.Error(), "x264 crf23") {
			t.Fatalf("%v", err)
		}
	})
	t.Run("only", func(t *testing.T) {
		cfg := testConfig(t, &fakeExec{vtVer: vtProbe()}, 1)
		cfg.Only = []string{"other"}
		res, err := Execute(ctx, cfg)
		if err != nil || len(res.Runs) != 0 {
			t.Fatalf("%v %v", err, res)
		}
	})
}

func vtProbe() string { return "visioncortex VTracer 0.6.5" }

func TestOSExec(t *testing.T) {
	r, err := OSExec{}.Run(context.Background(), "go", "version")
	if err != nil || !strings.Contains(r.Out, "go version") || r.Wall <= 0 {
		t.Fatalf("%v %+v", err, r)
	}
	if _, err := (OSExec{}).Run(context.Background(), "go", "no-such-subcommand"); err == nil {
		t.Fatal("failure not reported")
	}
	var tl tail
	big := bytes.Repeat([]byte("x"), 3*tailLimit)
	tl.Write(big)
	tl.Write([]byte("END"))
	if s := tl.String(); len(s) != tailLimit || !strings.HasSuffix(s, "END") {
		t.Fatalf("tail kept %d bytes", len(s))
	}
}
