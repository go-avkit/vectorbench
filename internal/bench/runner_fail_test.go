package bench

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
)

const vt = "visioncortex VTracer 0.6.5"

// Every step of a run can fail; each failure must reach the caller with the
// tool's own message, not be swallowed or replaced.
func TestExecuteStepFailures(t *testing.T) {
	cases := []struct {
		name string
		fx   fakeExec
	}{
		{"ffmpeg probe", fakeExec{fail: "ffmpeg -version"}},
		{"vtracer probe", fakeExec{fail: "vtracer --version"}},
		{"resvg probe", fakeExec{fail: "resvg --version"}},
		{"source conversion", fakeExec{fail: "part.y4m"}},
		{"png extraction", fakeExec{fail: "f_%03d.png"}},
		{"encode", fakeExec{fail: "libx264"}},
		{"quality of an encode", fakeExec{fail: "-lavfi"}},
		{"vtracer run", fakeExec{fail: "--input"}},
		{"resvg run", fakeExec{fail: "r_002.png"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fx := c.fx
			fx.vtVer = vt
			cfg := testConfig(t, &fx, 1)
			_, err := Execute(context.Background(), cfg)
			if err == nil || !strings.Contains(err.Error(), "boom") {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestExecuteBadOutputs(t *testing.T) {
	cases := []struct {
		name string
		fx   fakeExec
		want string
	}{
		{"source not written", fakeExec{skip: "part.y4m"}, "part.y4m"},
		{"frames not written", fakeExec{skip: "f_%03d.png"}, "f_001.png"},
		{"encode not written", fakeExec{skip: "libx264"}, "enc_00"},
		{"vector not written", fakeExec{skip: "--output"}, "f_001.svg"},
		{"malformed svg", fakeExec{badSVG: true}, "frame 1"},
		{"no psnr", fakeExec{say: "-lavfi", sayOut: "nothing\n"}, "PSNR"},
		{"no vmaf", fakeExec{say: "-lavfi", sayOut: "[psnr] PSNR average:30.00\n"}, "VMAF"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fx := c.fx
			fx.vtVer = vt
			cfg := testConfig(t, &fx, 1)
			_, err := Execute(context.Background(), cfg)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want %q, got %v", c.want, err)
			}
		})
	}
	t.Run("vector quality", func(t *testing.T) {
		cfg := testConfig(t, &fakeExec{vtVer: vt, fail: "r_%03d.png"}, 1)
		cfg.Variant = cfg.Variant[1:]
		if _, err := Execute(context.Background(), cfg); err == nil || !strings.Contains(err.Error(), "boom") {
			t.Fatalf("got %v", err)
		}
	})
}

func TestExecuteFilesystemFailures(t *testing.T) {
	ctx := context.Background()
	mk := func(t *testing.T) Config { return testConfig(t, &fakeExec{vtVer: vt}, 1) }
	dir := func(t *testing.T, p ...string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(p...), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	file := func(t *testing.T, p ...string) {
		t.Helper()
		pp := filepath.Join(p...)
		if err := os.MkdirAll(filepath.Dir(pp), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(pp, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("work under a file", func(t *testing.T) {
		cfg := mk(t)
		file(t, cfg.Work, "f")
		cfg.Work = filepath.Join(cfg.Work, "f", "sub")
		if _, err := Execute(ctx, cfg); err == nil {
			t.Fatal("accepted")
		}
	})
	t.Run("png dir is a file", func(t *testing.T) {
		cfg := mk(t)
		file(t, cfg.Work, "c1", "png")
		if _, err := Execute(ctx, cfg); err == nil {
			t.Fatal("accepted")
		}
	})
	t.Run("cache path is a directory", func(t *testing.T) {
		cfg := mk(t)
		dir(t, cfg.Work, "c1", "run_00_3.json")
		if _, err := Execute(ctx, cfg); err == nil {
			t.Fatal("accepted")
		}
	})
	t.Run("svg dir is a file", func(t *testing.T) {
		cfg := mk(t)
		file(t, cfg.Work, "c1", "svg_01_3")
		if _, err := Execute(ctx, cfg); err == nil {
			t.Fatal("accepted")
		}
	})
	t.Run("results is a directory", func(t *testing.T) {
		cfg := mk(t)
		dir(t, cfg.Work, "results.json", "x")
		if _, err := Execute(ctx, cfg); err == nil {
			t.Fatal("accepted")
		}
	})
	t.Run("prefix is garbage", func(t *testing.T) {
		cfg := mk(t)
		file(t, cfg.Work, "c1", "prefix.y4m")
		if _, err := Execute(ctx, cfg); err == nil {
			t.Fatal("accepted")
		}
	})
	t.Run("prefix is a directory", func(t *testing.T) {
		cfg := mk(t)
		dir(t, cfg.Work, "c1", "prefix.y4m")
		if _, err := Execute(ctx, cfg); err == nil {
			t.Fatal("accepted")
		}
	})
	t.Run("prefix unreadable", func(t *testing.T) {
		if runtime.GOOS == "windows" || os.Geteuid() == 0 {
			t.Skip("permissions are not enforced here")
		}
		cfg := mk(t)
		file(t, cfg.Work, "c1", "prefix.y4m")
		p := filepath.Join(cfg.Work, "c1", "prefix.y4m")
		if err := os.Chmod(p, 0); err != nil {
			t.Fatal(err)
		}
		if _, err := Execute(ctx, cfg); err == nil || !strings.Contains(err.Error(), "permission") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("fetch fails", func(t *testing.T) {
		cfg := mk(t)
		cfg.Clips[0].URL = "http://127.0.0.1:1/none.y4m"
		if _, err := Execute(ctx, cfg); err == nil || !strings.Contains(err.Error(), "clip c1") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("load is not a number", func(t *testing.T) {
		cfg := mk(t)
		cfg.Load = func() (float64, error) { return nan(), nil }
		if _, err := Execute(ctx, cfg); err == nil || !strings.Contains(err.Error(), "NaN") {
			t.Fatalf("got %v", err)
		}
	})
}

func nan() float64 { var z float64; return z / z }

func TestExecuteLoadReadLater(t *testing.T) {
	cfg := testConfig(t, &fakeExec{vtVer: vt}, 1)
	var n atomic.Int32
	cfg.Load = func() (float64, error) {
		if n.Add(1) == 1 {
			return 2, nil
		}
		return 0, errors.New("gone")
	}
	res, err := Execute(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if res.Machine.LoadStart != 2 || res.Machine.LoadEnd != -1 {
		t.Fatalf("%+v", res.Machine)
	}
	for _, r := range res.Runs {
		if r.Load1 != 0 {
			t.Fatalf("a failed read was recorded: %+v", r)
		}
	}
}

func TestQualityFFmpegMeasuresOnly(t *testing.T) {
	fx := &fakeExec{vtVer: "visioncortex VTracer 0.6.5"}
	cfg := testConfig(t, fx, 1)
	cfg.QualityFFmpeg = "qffmpeg"
	res, err := Execute(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if res.Tools["ffmpeg_quality"] == "" || res.Tools["ffmpeg"] == "" {
		t.Fatalf("tools: %+v", res.Tools)
	}
	n := 0
	for _, c := range fx.calls {
		if strings.Contains(c, "-lavfi") {
			n++
			if !strings.HasPrefix(c, "qffmpeg ") {
				t.Fatalf("quality measured by the wrong binary: %s", c)
			}
		} else if strings.HasPrefix(c, "qffmpeg ") && !strings.HasSuffix(c, "-version") {
			t.Fatalf("the quality binary encoded: %s", c)
		}
	}
	if n == 0 {
		t.Fatal("no quality call")
	}
	bad := &fakeExec{vtVer: "visioncortex VTracer 0.6.5", fail: "qffmpeg -version"}
	cfg = testConfig(t, bad, 1)
	cfg.QualityFFmpeg = "qffmpeg"
	if _, err := Execute(context.Background(), cfg); err == nil || !strings.Contains(err.Error(), "ffmpeg_quality") {
		t.Fatalf("%v", err)
	}
}
