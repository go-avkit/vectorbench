package bench

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestIoUDisjoint(t *testing.T) {
	a := Path{X0: 0, Y0: 0, X1: 10, Y1: 10}
	for name, b := range map[string]Path{
		"x only": {X0: 20, Y0: 0, X1: 30, Y1: 10},
		"y only": {X0: 0, Y0: 20, X1: 10, Y1: 30},
		"both":   {X0: 20, Y0: 20, X1: 30, Y1: 30},
	} {
		if v := IoU(a, b); v != 0 {
			t.Errorf("%s: %v", name, v)
		}
		if v := IoU(b, a); v != 0 {
			t.Errorf("%s reversed: %v", name, v)
		}
	}
}

func TestSummariseEmpty(t *testing.T) {
	s := Summarise(nil)
	if s.Pairs != 0 || s.Churn != 0 || s.MeanShift != 0 || s.AreaUnmatched != 0 {
		t.Fatalf("%+v", s)
	}
}

func TestMatchedEqualQuality(t *testing.T) {
	m := MatchedBytes([]RDPoint{{Bytes: 5, Q: 30}, {Bytes: 9, Q: 30}}, 30)
	if m.Bytes != 9 || m.Kind != MatchEstimated {
		t.Fatalf("%+v", m)
	}
}

func TestParseRefusalsAreJSONErrors(t *testing.T) {
	_, err := ParseResults([]byte("{"))
	if err == nil || strings.Contains(err.Error(), "schema") || strings.Contains(err.Error(), "no runs") {
		t.Fatalf("%v", err)
	}
	_, err = ParseManifest([]byte("{"))
	if err == nil || strings.Contains(err.Error(), "empty") {
		t.Fatalf("%v", err)
	}
	_, err = ParseToolPins([]byte("{"))
	if err == nil || !strings.Contains(err.Error(), "tools pins") {
		t.Fatalf("%v", err)
	}
	if ps, err := ParseToolPins([]byte(`[{"name":"a","version":"1","source":"s"}]`)); err != nil || len(ps) != 1 {
		t.Fatalf("%v %v", ps, err)
	}
}

func TestRenderOmitsEmptySections(t *testing.T) {
	r := &Results{Schema: SchemaVersion, Frames: 3, Tools: map[string]string{},
		Runs: []Run{{Clip: "c", Class: "screen", Variant: "x264 crf23", Family: "x264", Frames: 3, Bytes: 90, PSNR: 30, VMAF: 60}}}
	var buf bytes.Buffer
	if err := Render(&buf, r); err != nil {
		t.Fatal(err)
	}
	s := buf.String()
	if strings.Contains(s, "Matched VMAF") || strings.Contains(s, "Summary by content class") {
		t.Fatalf("empty sections printed:\n%s", s)
	}
}

func TestLoadFor(t *testing.T) {
	read := func(b string, err error) func(string) ([]byte, error) {
		return func(p string) ([]byte, error) {
			if p != "/proc/loadavg" {
				t.Errorf("path %s", p)
			}
			return []byte(b), err
		}
	}
	sysctl := func(b string, err error) func() ([]byte, error) {
		return func() ([]byte, error) { return []byte(b), err }
	}
	no := errors.New("no")
	if v, err := loadFor("linux", read("1.25 2 3 1/2 4\n", nil), nil); err != nil || v != 1.25 {
		t.Fatalf("%v %v", v, err)
	}
	if _, err := loadFor("linux", read("", no), nil); err != no {
		t.Fatalf("%v", err)
	}
	if _, err := loadFor("linux", read("garbage", nil), nil); err == nil {
		t.Fatal("garbage accepted")
	}
	for _, os := range []string{"darwin", "freebsd", "netbsd", "openbsd"} {
		if v, err := loadFor(os, nil, sysctl("{ 3.50 2.00 1.00 }\n", nil)); err != nil || v != 3.5 {
			t.Fatalf("%s: %v %v", os, v, err)
		}
		if _, err := loadFor(os, nil, sysctl("", no)); err != no {
			t.Fatalf("%s: %v", os, err)
		}
		if _, err := loadFor(os, nil, sysctl("junk", nil)); err == nil {
			t.Fatalf("%s: junk accepted", os)
		}
	}
	if _, err := loadFor("plan9", nil, nil); err == nil || !strings.Contains(err.Error(), "plan9") {
		t.Fatalf("%v", err)
	}
	if _, err := SystemLoad(); err != nil {
		t.Log("SystemLoad on this host:", err)
	}
}

func TestSVGLimits(t *testing.T) {
	oldB, oldP := svgBytesLimit, svgPathsLimit
	t.Cleanup(func() { svgBytesLimit, svgPathsLimit = oldB, oldP })
	svg := []byte(`<path d="M0 0 L1 1"/><path d="M0 0 L2 2"/>`)
	svgPathsLimit = 1
	if _, err := ParsePaths(svg); err == nil || !strings.Contains(err.Error(), "paths") {
		t.Fatalf("%v", err)
	}
	svgPathsLimit = 2
	if ps, err := ParsePaths(svg); err != nil || len(ps) != 2 {
		t.Fatalf("%v %v", ps, err)
	}
	svgBytesLimit = len(svg) - 1
	if _, err := ParsePaths(svg); err == nil || !strings.Contains(err.Error(), "larger") {
		t.Fatalf("%v", err)
	}
	svgBytesLimit = len(svg)
	if _, err := ParsePaths(svg); err != nil {
		t.Fatalf("%v", err)
	}
}

func TestSVGAttrAndColour(t *testing.T) {
	// an unterminated quote is no value
	if v, ok := attr(`d="M0 0`, "d"); ok {
		t.Fatalf("%q", v)
	}
	if v, ok := attr(`xd="1" d="2"`, "d"); !ok || v != "2" {
		t.Fatalf("%q %v", v, ok)
	}
	if v, ok := attr(`d=""`, "d"); !ok || v != "" {
		t.Fatalf("%q %v", v, ok)
	}
	for _, s := range []string{"#12345", "#1234567", "#12345g", "", "#"} {
		if r, g, b := parseHexColor(s); r|g|b != 0 {
			t.Errorf("%q gave %d %d %d", s, r, g, b)
		}
	}
	if r, g, b := parseHexColor("#102030"); r != 0x10 || g != 0x20 || b != 0x30 {
		t.Errorf("%d %d %d", r, g, b)
	}
	if r, g, b := parseHexColor("#abc"); r != 0xaa || g != 0xbb || b != 0xcc {
		t.Errorf("%d %d %d", r, g, b)
	}
	// numbers that are only signs, dots or exponents are refused
	for _, s := range []string{"-", ".", "+.", "e5", "-e5"} {
		if _, _, ok := scanNumber(s, 0); ok {
			t.Errorf("%q accepted", s)
		}
	}
	if v, i, ok := scanNumber("1e", 0); !ok || v != 1 || i != 1 {
		t.Errorf("1e: %v %d %v", v, i, ok)
	}
	if v, i, ok := scanNumber("2.5e+1x", 0); !ok || v != 25 || i != 6 {
		t.Errorf("2.5e+1: %v %d %v", v, i, ok)
	}
}

// fetchServer serves b whatever the request, with the given status.
func fetchServer(t *testing.T, b []byte, status int, short bool) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if short {
			w.Header().Set("Content-Length", strconv.Itoa(len(b)+1000))
		}
		w.WriteHeader(status)
		w.Write(b)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func y4mBytes(frames int) []byte {
	b := []byte("YUV4MPEG2 W4 H2 F1:1 C420\n")
	for i := 0; i < frames; i++ {
		b = append(b, "FRAME\n"...)
		b = append(b, make([]byte, 12)...)
	}
	return b
}

func TestFetchPrefixEveryFailure(t *testing.T) {
	ctx := context.Background()
	dest := func(t *testing.T) string { return filepath.Join(t.TempDir(), "d", "p.y4m") }

	t.Run("bad URL", func(t *testing.T) {
		if _, err := FetchPrefix(ctx, nil, "http://[::1", 2, dest(t)); err == nil {
			t.Fatal("accepted")
		}
	})
	t.Run("nil client, closed server", func(t *testing.T) {
		srv := fetchServer(t, nil, 200, false)
		srv.Close()
		if _, err := FetchPrefix(ctx, nil, srv.URL, 2, dest(t)); err == nil {
			t.Fatal("accepted")
		}
	})
	t.Run("404 with a valid body", func(t *testing.T) {
		srv := fetchServer(t, y4mBytes(3), 404, false)
		_, err := FetchPrefix(ctx, srv.Client(), srv.URL, 2, dest(t))
		if err == nil || !strings.Contains(err.Error(), "HTTP 404") || !strings.Contains(err.Error(), srv.URL) {
			t.Fatalf("%v", err)
		}
	})
	t.Run("200 and 206 are accepted", func(t *testing.T) {
		for _, st := range []int{200, 206} {
			srv := fetchServer(t, y4mBytes(3), st, false)
			if _, err := FetchPrefix(ctx, srv.Client(), srv.URL, 2, dest(t)); err != nil {
				t.Fatalf("%d: %v", st, err)
			}
		}
	})
	t.Run("garbage header names the URL", func(t *testing.T) {
		srv := fetchServer(t, []byte("not a y4m file\n"), 200, false)
		_, err := FetchPrefix(ctx, srv.Client(), srv.URL, 2, dest(t))
		if err == nil || !strings.Contains(err.Error(), srv.URL) {
			t.Fatalf("%v", err)
		}
	})
	t.Run("absurd prefix", func(t *testing.T) {
		srv := fetchServer(t, []byte("YUV4MPEG2 W16384 H16384 F1:1 C444p16\n"), 200, false)
		if _, err := FetchPrefix(ctx, srv.Client(), srv.URL, 1<<30, dest(t)); err == nil {
			t.Fatal("accepted")
		}
	})
	t.Run("second request fails", func(t *testing.T) {
		var n atomic.Int32
		b := y4mBytes(3)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if n.Add(1) > 1 {
				http.Error(w, "no", 500)
				return
			}
			w.Write(b)
		}))
		t.Cleanup(srv.Close)
		if _, err := FetchPrefix(ctx, srv.Client(), srv.URL, 2, dest(t)); err == nil || !strings.Contains(err.Error(), "500") {
			t.Fatalf("%v", err)
		}
	})
	t.Run("short body", func(t *testing.T) {
		srv := fetchServer(t, y4mBytes(1), 200, true)
		d := dest(t)
		if _, err := FetchPrefix(ctx, srv.Client(), srv.URL, 2, d); err == nil {
			t.Fatal("accepted")
		}
		if fileExists(d) || fileExists(d+".part") {
			t.Fatal("a cut download was left behind")
		}
	})
	t.Run("short but complete prefix of a longer file", func(t *testing.T) {
		srv := fetchServer(t, y4mBytes(1), 200, false)
		d := dest(t)
		_, err := FetchPrefix(ctx, srv.Client(), srv.URL, 2, d)
		if err == nil || !strings.Contains(err.Error(), "of") {
			t.Fatalf("%v", err)
		}
		if fileExists(d) {
			t.Fatal("kept")
		}
	})
	t.Run("directory under a file", func(t *testing.T) {
		srv := fetchServer(t, y4mBytes(3), 200, false)
		base := t.TempDir()
		f := filepath.Join(base, "f")
		os.WriteFile(f, nil, 0o644)
		if _, err := FetchPrefix(ctx, srv.Client(), srv.URL, 2, filepath.Join(f, "sub", "p.y4m")); err == nil {
			t.Fatal("accepted")
		}
	})
	t.Run("part is a directory", func(t *testing.T) {
		srv := fetchServer(t, y4mBytes(3), 200, false)
		d := dest(t)
		os.MkdirAll(d+".part", 0o755)
		if _, err := FetchPrefix(ctx, srv.Client(), srv.URL, 2, d); err == nil {
			t.Fatal("accepted")
		}
	})
	t.Run("dest is a non-empty directory", func(t *testing.T) {
		srv := fetchServer(t, y4mBytes(3), 200, false)
		d := dest(t)
		os.MkdirAll(filepath.Join(d, "x"), 0o755)
		if _, err := FetchPrefix(ctx, srv.Client(), srv.URL, 2, d); err == nil {
			t.Fatal("accepted")
		}
	})
}

func TestNoClockSkewInTestConfig(t *testing.T) {
	// guards the helper the other tests rely on
	if testConfig(t, &fakeExec{}, 0).Now().Before(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("clock")
	}
}
