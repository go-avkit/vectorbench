// Command vectorbench measures frame-by-frame vectorisation (VTracer) against
// x264, x265, SVT-AV1 and VP9 at matched PSNR and VMAF, per content type.
//
//	vectorbench run    --work DIR [--frames N] [--only a,b] ...   measure, write results.json
//	vectorbench report results.json [--out FILE]                  render Markdown tables
//	vectorbench pin    --work DIR [--out clips.json]              fetch the clips, print their SHA-256
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/go-avkit/vectorbench/internal/bench"
)

// Version is set by -ldflags "-X main.Version=v0.1.0"; a build from the module
// proxy reports its module version instead.
var Version = ""

var osExit = os.Exit

// newClient is the HTTP client for the clip downloads; tests replace it.
var newClient = func() *http.Client { return &http.Client{Timeout: 30 * time.Minute} }

func version() string {
	if Version != "" {
		return Version
	}
	return moduleVersion(debug.ReadBuildInfo())
}

// moduleVersion is the version the module proxy stamped into a build, or "dev".
func moduleVersion(bi *debug.BuildInfo, ok bool) string {
	if ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "dev"
}

// toolPins is the pin list a run checks; tests replace it.
var toolPins = bench.ToolPins

func main() {
	if err := RootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "vectorbench:", err)
		osExit(1)
	}
}

// RootCmd builds the command tree.
func RootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "vectorbench",
		Short:         "Benchmark frame-by-frame vectorisation against video codecs at matched quality",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       version(),
	}
	root.AddCommand(runCmd(), reportCmd(), pinCmd())
	return root
}

func runCmd() *cobra.Command {
	var (
		work, only, note, waiver, clipsFile string
		frames, jobs                        int
		maxLoad                             float64
		ffmpeg, vtracer, resvg, qffmpeg     string
		unpinned                            bool
	)
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Fetch the clips, encode and vectorise them, measure PSNR and VMAF, write results.json",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if work == "" {
				return errors.New("--work is required")
			}
			clips, err := loadClips(clipsFile)
			if err != nil {
				return err
			}
			pins, err := toolPins()
			if err != nil {
				return err
			}
			cfg := bench.Config{
				Work: work, Frames: frames, Clips: clips, Variant: bench.DefaultVariants(), Jobs: jobs,
				FFmpeg: ffmpeg, QualityFFmpeg: qffmpeg, VTracer: vtracer, Resvg: resvg,
				MaxLoad: maxLoad, LoadWaiver: waiver, AllowUnpinned: unpinned, Note: note,
				Version: version(), Log: cmd.ErrOrStderr(), Load: bench.SystemLoad, Pins: pins,
				Client: newClient(),
			}
			if only != "" {
				cfg.Only = strings.Split(only, ",")
			}
			res, err := bench.Execute(cmd.Context(), cfg)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "wrote %s (%d runs)\n", filepath.Join(work, "results.json"), len(res.Runs))
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&work, "work", "", "durable working directory for clips, frames and encodes (required)")
	f.IntVar(&frames, "frames", 24, "frames per clip (2 to 24)")
	f.StringVar(&only, "only", "", "comma-separated clip names (default all)")
	f.IntVar(&jobs, "jobs", 1, "parallel VTracer processes (1 keeps timings honest)")
	f.StringVar(&ffmpeg, "ffmpeg", "ffmpeg", "ffmpeg binary (with libx264, libx265, libsvtav1, libvpx-vp9, libvmaf)")
	f.StringVar(&qffmpeg, "ffmpeg-quality", "", "ffmpeg binary with libvmaf that measures PSNR and VMAF, when --ffmpeg has none (default: --ffmpeg)")
	f.StringVar(&vtracer, "vtracer", "vtracer", "vtracer binary")
	f.StringVar(&resvg, "resvg", "resvg", "resvg binary")
	f.Float64Var(&maxLoad, "max-load", 8, "refuse to start when the one-minute load is above this")
	f.StringVar(&waiver, "load-waiver", "", "why a run above --max-load goes ahead (stamped into the results)")
	f.BoolVar(&unpinned, "allow-unpinned-tools", false, "accept VTracer or resvg versions other than the pinned ones")
	f.StringVar(&note, "note", "", "free text stored in the results, e.g. how the process was pinned to a core")
	f.StringVar(&clipsFile, "clips", "", "clip manifest to use instead of the embedded one")
	return cmd
}

func loadClips(path string) ([]bench.Clip, error) {
	if path == "" {
		return bench.Manifest()
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return bench.ParseManifest(b)
}

func reportCmd() *cobra.Command {
	var out string
	cmd := &cobra.Command{
		Use:   "report RESULTS.json",
		Short: "Render a results file as Markdown tables",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			b, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}
			res, err := bench.ParseResults(b)
			if err != nil {
				return err
			}
			var w io.Writer = cmd.OutOrStdout()
			if out != "" {
				f, err := os.Create(out)
				if err != nil {
					return err
				}
				defer f.Close()
				w = f
			}
			return bench.Render(w, res)
		},
	}
	cmd.Flags().StringVar(&out, "out", "", "write to this file instead of standard output")
	return cmd
}

func pinCmd() *cobra.Command {
	var work, out, clipsFile string
	var repin bool
	cmd := &cobra.Command{
		Use:   "pin",
		Short: "Fetch each clip's first frames and write the manifest with their SHA-256",
		Long: `pin downloads the header and first 24 frames of every clip (a Range request),
computes the SHA-256 of those bytes and writes the manifest with the hashes
filled in. A clip that already has a hash is checked, not overwritten, unless
--repin is given. Read what was fetched before committing the result: the
first pin trusts the server once.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if work == "" {
				return errors.New("--work is required")
			}
			clips, err := loadClips(clipsFile)
			if err != nil {
				return err
			}
			client := newClient()
			for i, c := range clips {
				dest := filepath.Join(work, c.Name, "prefix.y4m")
				got, err := bench.FetchPrefix(cmd.Context(), client, c.URL, bench.PinFrames, dest)
				if err != nil {
					return err
				}
				if c.SHA256 != "" && c.SHA256 != got && !repin {
					return fmt.Errorf("%s: pinned %s, server now serves %s (use --repin to accept)", c.Name, c.SHA256, got)
				}
				clips[i].SHA256 = got
				fmt.Fprintf(cmd.ErrOrStderr(), "%s %s\n", got, c.Name)
			}
			// A list of plain strings and numbers always marshals.
			js, _ := json.MarshalIndent(clips, "", "  ")
			js = append(js, '\n')
			if out == "" {
				_, err = cmd.OutOrStdout().Write(js)
				return err
			}
			return os.WriteFile(out, js, 0o644)
		},
	}
	f := cmd.Flags()
	f.StringVar(&work, "work", "", "durable working directory (required)")
	f.StringVar(&out, "out", "", "write the manifest here (default standard output)")
	f.StringVar(&clipsFile, "clips", "", "manifest to start from instead of the embedded one")
	f.BoolVar(&repin, "repin", false, "accept a hash that differs from the pinned one")
	return cmd
}
