package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-avkit/vectorbench/internal/bench"
)

func execute(args ...string) (string, string, error) {
	cmd := RootCmd()
	var out, errb bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errb)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), errb.String(), err
}

func TestReport(t *testing.T) {
	res := bench.Results{
		Schema: bench.SchemaVersion, Tool: "t", Frames: 2, Started: time.Unix(0, 0), Finished: time.Unix(1, 0),
		Clips: []bench.ClipInfo{{Name: "c", Class: "screen", Width: 2, Height: 2, FPS: 30}},
		Runs:  []bench.Run{{Clip: "c", Class: "screen", Variant: "x264 crf23", Family: "x264", Frames: 2, Bytes: 10, PSNR: 40, VMAF: 90}},
	}
	js, _ := json.Marshal(res)
	dir := t.TempDir()
	in := filepath.Join(dir, "r.json")
	if err := os.WriteFile(in, js, 0o644); err != nil {
		t.Fatal(err)
	}
	out, _, err := execute("report", in)
	if err != nil || !strings.Contains(out, "x264 crf23") {
		t.Fatalf("%v\n%s", err, out)
	}
	dest := filepath.Join(dir, "r.md")
	if _, _, err := execute("report", in, "--out", dest); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dest); !strings.Contains(string(b), "x264 crf23") {
		t.Fatal("--out wrote nothing")
	}
}

func TestErrors(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(bad, []byte("{}"), 0o644)
	cases := [][]string{
		{"report"},
		{"report", filepath.Join(dir, "missing.json")},
		{"report", bad},
		{"run"},
		{"run", "--work", dir, "--clips", filepath.Join(dir, "missing.json")},
		{"pin"},
		{"run", "--bogus"},
		{"nothing"},
	}
	for _, args := range cases {
		if _, _, err := execute(args...); err == nil {
			t.Errorf("%v succeeded", args)
		}
	}
}

func TestRunRefusesOneFrame(t *testing.T) {
	_, _, err := execute("run", "--work", t.TempDir(), "--frames", "1")
	if err == nil || !strings.Contains(err.Error(), "frames") {
		t.Fatalf("%v", err)
	}
}

func TestVersionAndMain(t *testing.T) {
	out, _, err := execute("--version")
	if err != nil || !strings.Contains(out, "vectorbench") {
		t.Fatalf("%v %q", err, out)
	}
	Version = "v9.9.9"
	defer func() { Version = "" }()
	if version() != "v9.9.9" {
		t.Fatal("ldflags version ignored")
	}
}

func TestMainExits(t *testing.T) {
	code := -1
	osExit = func(c int) { code = c }
	defer func() { osExit = os.Exit }()
	old := os.Args
	defer func() { os.Args = old }()
	os.Args = []string{"vectorbench", "nothing"}
	main()
	if code != 1 {
		t.Fatalf("exit %d", code)
	}
}
