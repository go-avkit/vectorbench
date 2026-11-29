package bench

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Config is everything a run needs. Tests fill Exec, Fetch and Load with fakes.
type Config struct {
	Work    string // durable working directory (clips, frames, encodes, cache)
	Frames  int    // frames per clip, 1..PinFrames
	Clips   []Clip
	Only    []string // clip names to keep; empty = all
	Variant []Variant
	Jobs    int // parallel VTracer processes; 1 keeps the timings honest

	FFmpeg, VTracer, Resvg string
	// QualityFFmpeg measures PSNR and VMAF when no single ffmpeg build has both
	// the encoders and libvmaf; empty means FFmpeg does both.
	QualityFFmpeg string

	MaxLoad       float64 // refuse to start above this one-minute load
	LoadWaiver    string  // why a run above MaxLoad goes ahead anyway
	AllowUnpinned bool    // accept VTracer or resvg versions other than the pinned ones
	Note          string

	Version string
	Log     io.Writer
	Exec    Executor
	Client  *http.Client
	Load    func() (float64, error)
	Pins    []ToolPin
	Now     func() time.Time
}

func (c *Config) logf(format string, a ...any) {
	if c.Log != nil {
		fmt.Fprintf(c.Log, format+"\n", a...)
	}
}

// Execute runs the benchmark and returns the results; it also writes them to
// Work/results.json.
func Execute(ctx context.Context, cfg Config) (*Results, error) {
	if cfg.Frames < 2 || cfg.Frames > PinFrames {
		return nil, fmt.Errorf("frames must be between 2 and %d (the flicker proxy needs a pair)", PinFrames)
	}
	if cfg.Exec == nil {
		cfg.Exec = OSExec{}
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Jobs < 1 {
		cfg.Jobs = 1
	}
	res := &Results{Schema: SchemaVersion, Tool: cfg.Version, Started: cfg.Now().UTC(), Frames: cfg.Frames,
		Tools: map[string]string{}}
	host, _ := os.Hostname()
	res.Machine = Machine{Hostname: host, OS: runtime.GOOS, Arch: runtime.GOARCH, CPUs: runtime.NumCPU(),
		MaxLoad: cfg.MaxLoad, LoadWaiver: cfg.LoadWaiver, Note: cfg.Note, LoadStart: -1, LoadEnd: -1}
	if cfg.Load != nil {
		l, err := cfg.Load()
		if err == nil {
			res.Machine.LoadStart = l
		}
		switch {
		case err != nil && cfg.LoadWaiver == "":
			return nil, fmt.Errorf("cannot read the load average (%v): timings are not valid without it; pass --load-waiver REASON to go on", err)
		case err == nil && cfg.MaxLoad > 0 && l > cfg.MaxLoad && cfg.LoadWaiver == "":
			return nil, fmt.Errorf("one-minute load %.1f is above the limit %.1f: timings taken now would measure the machine, not the tools; wait, or pass --load-waiver REASON (it is stamped into the results)", l, cfg.MaxLoad)
		}
	}
	if err := os.MkdirAll(cfg.Work, 0o755); err != nil {
		return nil, err
	}
	if err := cfg.recordTools(ctx, res); err != nil {
		return nil, err
	}
	for _, c := range cfg.Clips {
		if len(cfg.Only) > 0 && !contains(cfg.Only, c.Name) {
			continue
		}
		info, runs, err := cfg.doClip(ctx, c, res.Tools)
		if err != nil {
			return nil, fmt.Errorf("clip %s: %w", c.Name, err)
		}
		res.Clips = append(res.Clips, info)
		res.Runs = append(res.Runs, runs...)
	}
	if cfg.Load != nil {
		if l, err := cfg.Load(); err == nil {
			res.Machine.LoadEnd = l
		}
	}
	res.Finished = cfg.Now().UTC()
	js, err := json.MarshalIndent(res, "", " ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(cfg.Work, "results.json"), append(js, '\n'), 0o644); err != nil {
		return nil, err
	}
	return res, nil
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// recordTools stores the version of every tool and checks the pinned ones.
func (cfg *Config) recordTools(ctx context.Context, res *Results) error {
	tools := []struct{ key, bin, flag string }{
		{"ffmpeg", cfg.FFmpeg, "-version"}, {"vtracer", cfg.VTracer, "--version"}, {"resvg", cfg.Resvg, "--version"},
	}
	if cfg.QualityFFmpeg != "" {
		tools = append(tools, struct{ key, bin, flag string }{"ffmpeg_quality", cfg.QualityFFmpeg, "-version"})
	}
	for _, t := range tools {
		r, err := cfg.Exec.Run(ctx, t.bin, t.flag)
		if err != nil {
			return fmt.Errorf("%s: %w", t.key, err)
		}
		res.Tools[t.key] = ParseVersionLine(r.Out)
	}
	for _, p := range cfg.Pins {
		got, ok := res.Tools[p.Name]
		if ok && strings.Contains(got, p.Version) {
			continue
		}
		if !cfg.AllowUnpinned {
			return fmt.Errorf("%s reports %q, the pinned version is %q (%s); install that one, or pass --allow-unpinned-tools", p.Name, got, p.Version, p.Source)
		}
		res.Tools[p.Name+"_unpinned"] = "pin " + p.Version + " not met"
	}
	return nil
}

var encVersion = map[string]*regexp.Regexp{
	"x264":   regexp.MustCompile(`x264 - core \d+[^\n]*`),
	"x265":   regexp.MustCompile(`HEVC encoder version[^\n]*`),
	"svtav1": regexp.MustCompile(`SVT \[version\][^\n]*`),
	"vp9":    regexp.MustCompile(`libvpx-vp9[^\n]*|Lavc[^\n]*libvpx[^\n]*`),
}

func (cfg *Config) doClip(ctx context.Context, c Clip, tools map[string]string) (ClipInfo, []Run, error) {
	dir := filepath.Join(cfg.Work, c.Name)
	info := ClipInfo{Name: c.Name, Class: c.Class, URL: c.URL, SHA256: c.SHA256, FPS: c.FPS}
	raw := filepath.Join(dir, "prefix.y4m")
	if !fileExists(raw) {
		cfg.logf("%s: fetching the first %d frames", c.Name, PinFrames)
		got, err := FetchPrefix(ctx, cfg.Client, c.URL, PinFrames, raw)
		if err != nil {
			return info, nil, err
		}
		if err := VerifyPin(c.Name, got, c.SHA256); err != nil {
			os.Remove(raw)
			return info, nil, err
		}
	}
	hdr, err := readHeader(raw)
	if err != nil {
		return info, nil, err
	}
	info.Width, info.Height = hdr.Width, hdr.Height
	n := cfg.Frames
	src := filepath.Join(dir, "src.y4m")
	pngDir := filepath.Join(dir, "png")
	if !fileExists(src) {
		if _, err := cfg.Exec.Run(ctx, cfg.FFmpeg, "-hide_banner", "-nostdin", "-y", "-i", raw,
			"-frames:v", strconv.Itoa(n), "-pix_fmt", "yuv420p", src+".part.y4m"); err != nil {
			return info, nil, err
		}
		if err := os.Rename(src+".part.y4m", src); err != nil {
			return info, nil, err
		}
	}
	if !fileExists(filepath.Join(pngDir, frameName("f_%03d.png", n))) {
		if err := os.MkdirAll(pngDir, 0o755); err != nil {
			return info, nil, err
		}
		if _, err := cfg.Exec.Run(ctx, cfg.FFmpeg, "-hide_banner", "-nostdin", "-y", "-i", src,
			filepath.Join(pngDir, "f_%03d.png")); err != nil {
			return info, nil, err
		}
	}
	var runs []Run
	var pngBytes int64
	for i := 1; i <= n; i++ {
		st, err := os.Stat(filepath.Join(pngDir, frameName("f_%03d.png", i)))
		if err != nil {
			return info, nil, err
		}
		pngBytes += st.Size()
	}
	runs = append(runs, Run{Clip: c.Name, Class: c.Class, Variant: "PNG lossless", Family: "png", Frames: n,
		Bytes: pngBytes, PSNR: PSNRInf, VMAF: 100})
	for vi, v := range cfg.Variant {
		cache := filepath.Join(dir, fmt.Sprintf("run_%02d_%d.json", vi, n))
		if b, err := os.ReadFile(cache); err == nil {
			var r Run
			if json.Unmarshal(b, &r) == nil && r.Variant == v.Label && r.Frames == n {
				runs = append(runs, r)
				continue
			}
		}
		r := Run{Clip: c.Name, Class: c.Class, Variant: v.Label, Family: v.Family, Frames: n}
		if cfg.Load != nil {
			if l, err := cfg.Load(); err == nil {
				r.Load1 = l
			}
		}
		if v.Vector() {
			err = cfg.doVector(ctx, &r, v, dir, pngDir, src, vi, c.FPS)
		} else {
			err = cfg.doEncode(ctx, &r, v, dir, src, vi, tools)
		}
		if err != nil {
			return info, nil, fmt.Errorf("%s: %w", v.Label, err)
		}
		b, _ := json.Marshal(r)
		if err := os.WriteFile(cache, b, 0o644); err != nil {
			return info, nil, err
		}
		cfg.logf("%s / %s: %d B, PSNR %.2f, VMAF %.1f", c.Name, v.Label, r.Bytes, r.PSNR, r.VMAF)
		runs = append(runs, r)
	}
	return info, runs, nil
}

func frameName(pattern string, i int) string { return fmt.Sprintf(pattern, i) }

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

func readHeader(path string) (Y4M, error) {
	f, err := os.Open(path)
	if err != nil {
		return Y4M{}, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, MaxHeaderLen))
	if err != nil {
		return Y4M{}, err
	}
	return ParseY4MHeader(b)
}

func (cfg *Config) doEncode(ctx context.Context, r *Run, v Variant, dir, src string, vi int, tools map[string]string) error {
	enc := filepath.Join(dir, fmt.Sprintf("enc_%02d.%s", vi, v.Ext))
	args := append([]string{"-hide_banner", "-nostdin", "-y", "-i", src}, v.Args...)
	args = append(args, "-pix_fmt", "yuv420p", "-an", enc)
	er, err := cfg.Exec.Run(ctx, cfg.FFmpeg, args...)
	if err != nil {
		return err
	}
	r.EncodeWallS, r.EncodeCPUS = er.Wall.Seconds(), er.CPU.Seconds()
	if re := encVersion[v.Family]; re != nil {
		if m := re.FindString(er.Out); m != "" {
			tools[v.Family] = strings.TrimSpace(m)
		}
	}
	st, err := os.Stat(enc)
	if err != nil {
		return err
	}
	r.Bytes = st.Size()
	r.PSNR, r.VMAF, err = cfg.quality(ctx, []string{"-i", enc}, src)
	return err
}

// quality compares a distorted input against the lossless source and returns
// PSNR and VMAF.
func (cfg *Config) quality(ctx context.Context, distArgs []string, src string) (float64, float64, error) {
	args := append([]string{"-hide_banner", "-nostdin"}, distArgs...)
	args = append(args, "-i", src, "-lavfi",
		// Both inputs are re-stamped by frame index: containers with a
		// millisecond time base (mkv, webm) otherwise pair frame k with
		// frame k-1 of the y4m source and report a false ~29 dB.
		"[0:v]format=yuv420p,settb=1/1000,setpts=N,split[a][b];[1:v]format=yuv420p,settb=1/1000,setpts=N,split[c][d];[a][c]psnr;[b][d]libvmaf=n_threads=4",
		"-f", "null", "-")
	bin := cfg.FFmpeg
	if cfg.QualityFFmpeg != "" {
		bin = cfg.QualityFFmpeg
	}
	r, err := cfg.Exec.Run(ctx, bin, args...)
	if err != nil {
		return 0, 0, err
	}
	p, err := ParsePSNR(r.Out)
	if err != nil {
		return 0, 0, err
	}
	vm, err := ParseVMAF(r.Out)
	return p, vm, err
}

func (cfg *Config) doVector(ctx context.Context, r *Run, v Variant, dir, pngDir, src string, vi int, fps float64) error {
	n := r.Frames
	svgDir := filepath.Join(dir, fmt.Sprintf("svg_%02d_%d", vi, n))
	if err := os.MkdirAll(svgDir, 0o755); err != nil {
		return err
	}
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		sem  = make(chan struct{}, cfg.Jobs)
		errs = make([]error, n+1)
	)
	for i := 1; i <= n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			in := filepath.Join(pngDir, frameName("f_%03d.png", i))
			svg := filepath.Join(svgDir, frameName("f_%03d.svg", i))
			png := filepath.Join(svgDir, frameName("r_%03d.png", i))
			args := append([]string{"--input", in, "--output", svg}, v.Args...)
			vr, err := cfg.Exec.Run(ctx, cfg.VTracer, args...)
			if err != nil {
				errs[i] = err
				return
			}
			mu.Lock()
			r.VectoriseWallS += vr.Wall.Seconds()
			r.VectoriseCPUS += vr.CPU.Seconds()
			mu.Unlock()
			_, errs[i] = cfg.Exec.Run(ctx, cfg.Resvg, svg, png)
		}(i)
	}
	wg.Wait()
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	var prev []Path
	var churns []Churn
	var sum int
	r.PathsMin = -1
	for i := 1; i <= n; i++ {
		b, err := os.ReadFile(filepath.Join(svgDir, frameName("f_%03d.svg", i)))
		if err != nil {
			return err
		}
		r.Bytes += int64(len(b))
		r.GzipBytes += gzipLen(b)
		paths, err := ParsePaths(b)
		if err != nil {
			return fmt.Errorf("frame %d: %w", i, err)
		}
		k := len(paths)
		sum += k
		if r.PathsMin < 0 || k < r.PathsMin {
			r.PathsMin = k
		}
		if k > r.PathsMax {
			r.PathsMax = k
		}
		if i > 1 {
			churns = append(churns, MatchPaths(prev, paths))
		}
		prev = paths
	}
	r.PathsMean = float64(sum) / float64(n)
	cs := Summarise(churns)
	r.Churn = &cs
	var err error
	r.PSNR, r.VMAF, err = cfg.quality(ctx, []string{"-framerate", strconv.FormatFloat(fps, 'f', -1, 64),
		"-i", filepath.Join(svgDir, "r_%03d.png")}, src)
	return err
}

func gzipLen(b []byte) int64 {
	var buf bytes.Buffer
	w, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	w.Write(b)
	w.Close()
	return int64(buf.Len())
}
