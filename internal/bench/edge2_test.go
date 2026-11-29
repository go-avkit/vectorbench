package bench

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

func TestY4MHeaderBounds(t *testing.T) {
	base := "YUV4MPEG2 W4 H2 C420"
	pad := func(n int) []byte { // a header whose newline is at index n
		return []byte(base + strings.Repeat(" ", n-len(base)) + "\n")
	}
	if _, err := ParseY4MHeader(pad(MaxHeaderLen - 1)); err != nil {
		t.Fatalf("newline at %d: %v", MaxHeaderLen-1, err)
	}
	if _, err := ParseY4MHeader(pad(MaxHeaderLen)); err == nil || !strings.Contains(err.Error(), "longer") {
		t.Fatalf("newline at %d: %v", MaxHeaderLen, err)
	}
	long := []byte(strings.Repeat("a", MaxHeaderLen))
	if _, err := ParseY4MHeader(long); err == nil || !strings.Contains(err.Error(), "longer") {
		t.Fatalf("%v", err)
	}
	if _, err := ParseY4MHeader(long[:MaxHeaderLen-1]); err == nil || !strings.Contains(err.Error(), "no newline") {
		t.Fatalf("%v", err)
	}
	for _, h := range []string{"H0", "H-1", "H16385", "Hx"} {
		if _, err := ParseY4MHeader([]byte("YUV4MPEG2 W4 " + h + "\n")); err == nil || !strings.Contains(err.Error(), "bad height") {
			t.Errorf("%s: %v", h, err)
		}
	}
	for _, w := range []string{"W0", "W-1", "W16385", "Wx"} {
		if _, err := ParseY4MHeader([]byte("YUV4MPEG2 H4 " + w + "\n")); err == nil || !strings.Contains(err.Error(), "bad width") {
			t.Errorf("%s: %v", w, err)
		}
	}
	if h, err := ParseY4MHeader([]byte("YUV4MPEG2 W16384 H16384 Cmono\n")); err != nil || h.Height != MaxDimension {
		t.Fatalf("%v", err)
	}
	if _, err := ParseY4MHeader([]byte("YUV4MPEG2 W4 H2 C420alpha\n")); err == nil || !strings.Contains(err.Error(), "alpha planes") {
		t.Fatalf("%v", err)
	}
	if _, err := (Y4M{Width: 4, Height: 2, Chroma: "bogus", HeaderLen: 10}).PrefixLen(1); err == nil || !strings.Contains(err.Error(), "chroma") {
		t.Fatalf("%v", err)
	}
	if f := (Y4M{FPSNum: 5}).FPS(); f != 0 {
		t.Fatalf("%v", f)
	}
	if f := (Y4M{FPSNum: 30000, FPSDen: 1001}).FPS(); f < 29.9 || f > 30 {
		t.Fatalf("%v", f)
	}
}

// A body cut short on the header request only is an error at the header, not
// something the second request papers over.
func TestFetchHeaderBodyCut(t *testing.T) {
	b := y4mBytes(3)
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) == 1 {
			w.Header().Set("Content-Length", strconv.Itoa(len(b)+5000))
			w.Write(b[:30])
			return
		}
		w.Write(b)
	}))
	t.Cleanup(srv.Close)
	d := filepath.Join(t.TempDir(), "p.y4m")
	_, err := FetchPrefix(context.Background(), srv.Client(), srv.URL, 2, d)
	if err == nil || !strings.Contains(err.Error(), "EOF") || n.Load() != 1 {
		t.Fatalf("%v after %d requests", err, n.Load())
	}
}

func TestFetchFileErrorsAreNamed(t *testing.T) {
	srv := fetchServer(t, y4mBytes(3), 200, false)
	ctx := context.Background()
	base := t.TempDir()
	f := filepath.Join(base, "f")
	os.WriteFile(f, nil, 0o644)
	if _, err := FetchPrefix(ctx, srv.Client(), srv.URL, 2, filepath.Join(f, "sub", "p.y4m")); err == nil || !strings.Contains(err.Error(), "mkdir") {
		t.Fatalf("%v", err)
	}
	d := filepath.Join(base, "p.y4m")
	os.MkdirAll(d+".part", 0o755)
	if _, err := FetchPrefix(ctx, srv.Client(), srv.URL, 2, d); err == nil || !strings.Contains(err.Error(), ".part") {
		t.Fatalf("%v", err)
	}
}

func TestExecuteErrorsAreNamed(t *testing.T) {
	ctx := context.Background()
	mk := func(t *testing.T) Config { return testConfig(t, &fakeExec{vtVer: vt}, 1) }
	t.Run("work under a file", func(t *testing.T) {
		cfg := mk(t)
		f := filepath.Join(cfg.Work, "f")
		os.WriteFile(f, nil, 0o644)
		cfg.Work = filepath.Join(f, "sub")
		if _, err := Execute(ctx, cfg); err == nil || strings.HasPrefix(err.Error(), "clip") || !strings.Contains(err.Error(), "mkdir") {
			t.Fatalf("%v", err)
		}
	})
	t.Run("fetch status", func(t *testing.T) {
		cfg := mk(t)
		srv := fetchServer(t, y4mBytes(3), 404, false)
		cfg.Clips[0].URL = srv.URL
		if _, err := Execute(ctx, cfg); err == nil || !strings.Contains(err.Error(), "HTTP 404") {
			t.Fatalf("%v", err)
		}
	})
	t.Run("png dir is a file", func(t *testing.T) {
		cfg := mk(t)
		p := filepath.Join(cfg.Work, "c1", "png")
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, nil, 0o644)
		if _, err := Execute(ctx, cfg); err == nil || !strings.Contains(err.Error(), "mkdir") {
			t.Fatalf("%v", err)
		}
	})
	t.Run("svg dir is a file", func(t *testing.T) {
		cfg := mk(t)
		p := filepath.Join(cfg.Work, "c1", "svg_01_3")
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, nil, 0o644)
		if _, err := Execute(ctx, cfg); err == nil || !strings.Contains(err.Error(), "mkdir") {
			t.Fatalf("%v", err)
		}
	})
	t.Run("prefix is a directory", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("directory reads fail differently")
		}
		cfg := mk(t)
		os.MkdirAll(filepath.Join(cfg.Work, "c1", "prefix.y4m"), 0o755)
		if _, err := Execute(ctx, cfg); err == nil || !strings.Contains(err.Error(), "directory") {
			t.Fatalf("%v", err)
		}
	})
}
