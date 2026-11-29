package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/go-avkit/vectorbench/internal/bench"
)

func y4m(frames int) []byte {
	b := []byte("YUV4MPEG2 W4 H2 F1:1 C420\n")
	for i := 0; i < frames; i++ {
		b = append(b, "FRAME\n"...)
		b = append(b, make([]byte, 12)...)
	}
	return b
}

// pinFixture serves one clip over TLS and writes a manifest naming it.
func pinFixture(t *testing.T, sha string) (manifest, work string) {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(y4m(24))
	}))
	t.Cleanup(srv.Close)
	old := newClient
	newClient = srv.Client
	t.Cleanup(func() { newClient = old })
	dir := t.TempDir()
	js, _ := json.Marshal([]map[string]any{{"name": "c1", "class": "screen", "desc": "d", "url": srv.URL, "fps": 30, "sha256": sha}})
	manifest = filepath.Join(dir, "clips.json")
	if err := os.WriteFile(manifest, js, 0o644); err != nil {
		t.Fatal(err)
	}
	return manifest, filepath.Join(dir, "work")
}

func TestPin(t *testing.T) {
	manifest, work := pinFixture(t, "")
	out, errb, err := execute("pin", "--work", work, "--clips", manifest)
	if err != nil {
		t.Fatal(err)
	}
	var cs []map[string]any
	if err := json.Unmarshal([]byte(out), &cs); err != nil || len(cs) != 1 {
		t.Fatalf("%v %q", err, out)
	}
	sha, _ := cs[0]["sha256"].(string)
	if len(sha) != 64 || !strings.Contains(errb, sha+" c1") {
		t.Fatalf("sha %q, stderr %q", sha, errb)
	}
	// --out writes the manifest instead of printing it
	dest := filepath.Join(t.TempDir(), "m.json")
	out, _, err = execute("pin", "--work", work, "--clips", manifest, "--out", dest)
	if err != nil || out != "" {
		t.Fatalf("%v %q", err, out)
	}
	if b, _ := os.ReadFile(dest); !strings.Contains(string(b), sha) {
		t.Fatalf("manifest not written: %s", b)
	}
	// a pinned clip whose hash still matches is accepted
	manifest2, work2 := pinFixture(t, sha)
	if _, _, err := execute("pin", "--work", work2, "--clips", manifest2); err != nil {
		t.Fatal(err)
	}
}

func TestPinRefusals(t *testing.T) {
	manifest, work := pinFixture(t, strings.Repeat("0", 64))
	_, _, err := execute("pin", "--work", work, "--clips", manifest)
	if err == nil || !strings.Contains(err.Error(), "server now serves") || !strings.Contains(err.Error(), "c1") {
		t.Fatalf("%v", err)
	}
	out, _, err := execute("pin", "--work", work, "--clips", manifest, "--repin")
	if err != nil || strings.Contains(out, strings.Repeat("0", 64)) {
		t.Fatalf("%v %s", err, out)
	}
	// the manifest cannot be written
	dir := t.TempDir()
	if _, _, err := execute("pin", "--work", work, "--clips", manifest, "--repin", "--out", dir); err == nil {
		t.Fatal("wrote to a directory")
	}
	// nothing to fetch from
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	srv.Close()
	old := newClient
	newClient = srv.Client
	defer func() { newClient = old }()
	js, _ := json.Marshal([]map[string]any{{"name": "c1", "class": "screen", "url": srv.URL, "fps": 30}})
	m := filepath.Join(dir, "m.json")
	os.WriteFile(m, js, 0o644)
	if _, _, err := execute("pin", "--work", work+"2", "--clips", m); err == nil {
		t.Fatal("fetched from a closed server")
	}
	if _, _, err := execute("pin", "--work", work, "--clips", filepath.Join(dir, "none.json")); err == nil {
		t.Fatal("missing manifest accepted")
	}
}

func TestModuleVersion(t *testing.T) {
	mk := func(v string) *debug.BuildInfo { return &debug.BuildInfo{Main: debug.Module{Version: v}} }
	for _, c := range []struct {
		bi   *debug.BuildInfo
		ok   bool
		want string
	}{
		{mk("v1.2.3"), true, "v1.2.3"},
		{mk("v1.2.3"), false, "dev"},
		{mk(""), true, "dev"},
		{mk("(devel)"), true, "dev"},
	} {
		if got := moduleVersion(c.bi, c.ok); got != c.want {
			t.Errorf("%+v %v: %q", c.bi.Main, c.ok, got)
		}
	}
}

func TestRunRefusesBrokenPins(t *testing.T) {
	old := toolPins
	toolPins = func() ([]bench.ToolPin, error) { return nil, errors.New("pins broken") }
	defer func() { toolPins = old }()
	if _, _, err := execute("run", "--work", t.TempDir()); err == nil || !strings.Contains(err.Error(), "pins broken") {
		t.Fatalf("%v", err)
	}
}

func TestReportOutIsADirectory(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "g.json")
	os.WriteFile(good, []byte(`{"schema":1,"runs":[{"clip":"c","class":"screen","variant":"v","family":"x264","frames":2,"bytes":1}]}`), 0o644)
	if _, _, err := execute("report", good, "--out", dir); err == nil || !strings.Contains(err.Error(), dir) {
		t.Fatalf("%v", err)
	}
}

func TestRunMessages(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.json")
	os.WriteFile(bad, []byte("[]"), 0o644)
	// --clips keeps a missed refusal from reaching the network
	for _, c := range []string{"run", "pin"} {
		if _, _, err := execute(c, "--clips", bad); err == nil || !strings.Contains(err.Error(), "--work is required") {
			t.Fatalf("%s: %v", c, err)
		}
	}
	if _, _, err := execute("run", "--work", dir, "--clips", bad); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("%v", err)
	}
	if _, _, err := execute("run", "--work", dir, "--clips", filepath.Join(dir, "none.json")); err == nil || !strings.Contains(err.Error(), "none.json") {
		t.Fatalf("%v", err)
	}
	// with the load waived, the first tool that cannot start is named
	_, _, err := execute("run", "--work", filepath.Join(dir, "w"), "--only", "a,b", "--max-load", "1e9",
		"--load-waiver", "test host has no load average on windows", "--ffmpeg", filepath.Join(dir, "no-ffmpeg"))
	if err == nil || !strings.Contains(err.Error(), "ffmpeg") {
		t.Fatalf("%v", err)
	}
	if _, _, err := execute("report", bad); err == nil || !strings.Contains(err.Error(), "results") {
		t.Fatalf("%v", err)
	}
	if _, _, err := execute("report", filepath.Join(dir, "none.json")); err == nil || !strings.Contains(err.Error(), "none.json") {
		t.Fatalf("%v", err)
	}
	good := filepath.Join(dir, "g.json")
	os.WriteFile(good, []byte(`{"schema":1,"runs":[{"clip":"c","class":"screen","variant":"v","family":"x264","frames":2,"bytes":1}]}`), 0o644)
	if _, _, err := execute("report", good, "--out", dir); err == nil {
		t.Fatal("wrote the report to a directory")
	}
}
