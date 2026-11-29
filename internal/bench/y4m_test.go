package bench

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseY4MHeader(t *testing.T) {
	line := "YUV4MPEG2 W1920 H1080 F24:1 Ip A1:1 C420jpeg XYSCSS=420JPEG\n"
	h, err := ParseY4MHeader([]byte(line + "FRAME\n"))
	if err != nil {
		t.Fatal(err)
	}
	if h.Width != 1920 || h.Height != 1080 || h.FPS() != 24 || h.HeaderLen != len(line) {
		t.Fatalf("%+v", h)
	}
	fb, _ := h.FrameBytes()
	if fb != 1920*1080*3/2 {
		t.Fatalf("frame bytes %d", fb)
	}
	p, err := h.PrefixLen(24)
	if err != nil || p != int64(h.HeaderLen)+24*(fb+6) {
		t.Fatalf("prefix %d %v", p, err)
	}
}

func TestY4MFrameSizes(t *testing.T) {
	cases := map[string]int64{
		"422": 4 * 2 * 2, "444": 4 * 2 * 3, "mono": 8,
		"420p10": 12 * 2, "444p12": 24 * 2, "420": 12,
	}
	for c, want := range cases {
		h := Y4M{Width: 4, Height: 2, Chroma: c}
		got, err := h.FrameBytes()
		if err != nil || got != want {
			t.Errorf("%s: %d %v, want %d", c, got, err, want)
		}
	}
	// odd sizes round the chroma planes up
	h := Y4M{Width: 5, Height: 3, Chroma: "420"}
	if got, _ := h.FrameBytes(); got != 15+2*3*2 {
		t.Errorf("odd 420: %d", got)
	}
}

func TestParseY4MHeaderRefusals(t *testing.T) {
	bad := []string{
		"", "YUV4MPEG2 W16 H16", "MPEG W16 H16\n", "YUV4MPEG2 H16\n", "YUV4MPEG2 W0 H16\n",
		"YUV4MPEG2 W99999 H16\n", "YUV4MPEG2 W16 H16 F0:0\n", "YUV4MPEG2 W16 H16 Cfoo\n",
		"YUV4MPEG2 W16 H16 C420p99\n", "YUV4MPEG2 W16 H16 C420alpha\n", "YUV4MPEG2 W16 Hx\n",
		"YUV4MPEG2 W16 H16 F:\n",
		"YUV4MPEG2 " + strings.Repeat("W16 ", 2000) + "\n",
	}
	for _, s := range bad {
		if _, err := ParseY4MHeader([]byte(s)); err == nil {
			t.Errorf("accepted %.40q", s)
		}
	}
	if _, err := (Y4M{Width: 16, Height: 16, Chroma: "420", HeaderLen: 10}).PrefixLen(0); err == nil {
		t.Error("zero frames accepted")
	}
	if _, err := (Y4M{Width: MaxDimension, Height: MaxDimension, Chroma: "444p16", HeaderLen: 10}).PrefixLen(1 << 20); err == nil {
		t.Error("absurd prefix accepted")
	}
}

func FuzzParseY4MHeader(f *testing.F) {
	f.Add([]byte("YUV4MPEG2 W1920 H1080 F24:1 C420\n"))
	f.Add([]byte("YUV4MPEG2 W2 H2 C444p10\nFRAME\n"))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, b []byte) {
		h, err := ParseY4MHeader(b)
		if err != nil {
			return
		}
		if h.Width <= 0 || h.Height <= 0 || h.Width > MaxDimension || h.Height > MaxDimension || h.HeaderLen <= 0 || h.HeaderLen > len(b) {
			t.Fatalf("accepted %+v", h)
		}
		if p, err := h.PrefixLen(24); err == nil && p <= 0 {
			t.Fatalf("prefix %d", p)
		}
	})
}

// y4mFile builds a tiny stream of n frames of 4x2 4:2:0.
func y4mFile(n int) []byte {
	b := []byte("YUV4MPEG2 W4 H2 F1:1 C420\n")
	for i := 0; i < n; i++ {
		b = append(b, "FRAME\n"...)
		b = append(b, make([]byte, 12)...)
	}
	return b
}

func TestFetchPrefixRange(t *testing.T) {
	full := y4mFile(10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "x.y4m", time.Time{}, strings.NewReader(string(full)))
	}))
	defer srv.Close()
	dest := filepath.Join(t.TempDir(), "d", "p.y4m")
	got, err := FetchPrefix(context.Background(), srv.Client(), srv.URL, 3, dest)
	if err != nil {
		t.Fatal(err)
	}
	want := 26 + 3*18
	sum := sha256.Sum256(full[:want])
	if got != hex.EncodeToString(sum[:]) {
		t.Fatal("hash differs from the first 3 frames")
	}
	if st, _ := os.Stat(dest); st.Size() != int64(want) {
		t.Fatalf("size %d, want %d", st.Size(), want)
	}
	if err := VerifyPin("c", got, got); err != nil {
		t.Fatal(err)
	}
	if err := VerifyPin("c", got, strings.Repeat("0", 64)); err == nil || !strings.Contains(err.Error(), "mismatch") {
		t.Fatalf("mismatch not refused: %v", err)
	}
	if err := VerifyPin("c", got, ""); err == nil || !strings.Contains(err.Error(), got) {
		t.Fatalf("missing pin not refused with the computed hash: %v", err)
	}
}

func TestFetchPrefixServerIgnoresRange(t *testing.T) {
	full := y4mFile(10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(full) }))
	defer srv.Close()
	dest := filepath.Join(t.TempDir(), "p.y4m")
	if _, err := FetchPrefix(context.Background(), srv.Client(), srv.URL, 2, dest); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(dest); st.Size() != int64(26+2*18) {
		t.Fatalf("kept %d bytes", st.Size())
	}
}

func TestFetchPrefixFailures(t *testing.T) {
	short := y4mFile(1)
	cases := map[string]http.HandlerFunc{
		"truncated": func(w http.ResponseWriter, r *http.Request) { w.Write(short) },
		"404":       func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) },
		"not y4m":   func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("hello\n")) },
	}
	for name, h := range cases {
		srv := httptest.NewServer(h)
		dest := filepath.Join(t.TempDir(), "p.y4m")
		if _, err := FetchPrefix(context.Background(), srv.Client(), srv.URL, 5, dest); err == nil {
			t.Errorf("%s: no error", name)
		}
		if fileExists(dest) || fileExists(dest+".part") {
			t.Errorf("%s: left a file behind", name)
		}
		srv.Close()
	}
}
