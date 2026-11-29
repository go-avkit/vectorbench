package bench

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// SchemaVersion is bumped when the results JSON changes shape.
const SchemaVersion = 1

// Results is the file a run writes: what was measured, with what, on what.
type Results struct {
	Schema   int               `json:"schema"`
	Tool     string            `json:"vectorbench"` // version of this program
	Started  time.Time         `json:"started"`
	Finished time.Time         `json:"finished"`
	Frames   int               `json:"frames"`
	Machine  Machine           `json:"machine"`
	Tools    map[string]string `json:"tool_versions"`
	Clips    []ClipInfo        `json:"clips"`
	Runs     []Run             `json:"runs"`
}

// Machine says where the timings were taken. LoadStart and LoadEnd are the
// one-minute load average before the first and after the last measurement
// (-1 when unreadable); LoadWaiver is non-empty when the run was started above
// the load limit on purpose.
type Machine struct {
	Hostname   string  `json:"hostname"`
	OS         string  `json:"os"`
	Arch       string  `json:"arch"`
	CPUs       int     `json:"cpus"`
	LoadStart  float64 `json:"load1_start"`
	LoadEnd    float64 `json:"load1_end"`
	MaxLoad    float64 `json:"max_load"`
	LoadWaiver string  `json:"load_waiver,omitempty"`
	Note       string  `json:"note,omitempty"` // e.g. "taskset -c 9, VPN open"
}

// ClipInfo records what was actually fetched.
type ClipInfo struct {
	Name   string  `json:"name"`
	Class  string  `json:"class"`
	URL    string  `json:"url"`
	SHA256 string  `json:"sha256"`
	Width  int     `json:"width"`
	Height int     `json:"height"`
	FPS    float64 `json:"fps"`
}

// Run is one variant (an encoder setting or a VTracer preset) on one clip.
type Run struct {
	Clip    string `json:"clip"`
	Class   string `json:"class"`
	Variant string `json:"variant"`
	Family  string `json:"family"` // x264, x265, svtav1, vp9, vtracer, png
	Frames  int    `json:"frames"`

	Load1 float64 `json:"load1"` // one-minute load when the run started, -1 unknown

	Bytes     int64   `json:"bytes"`
	GzipBytes int64   `json:"gzip_bytes,omitempty"` // vector variants only
	PSNR      float64 `json:"psnr_db"`
	VMAF      float64 `json:"vmaf"`

	// Seconds. Encode* is the encoder process, Vectorise* the sum over the
	// frames of the VTracer process. Wall is elapsed time, CPU is user plus
	// system time of the process.
	EncodeWallS    float64 `json:"encode_wall_s,omitempty"`
	EncodeCPUS     float64 `json:"encode_cpu_s,omitempty"`
	VectoriseWallS float64 `json:"vectorise_wall_s,omitempty"`
	VectoriseCPUS  float64 `json:"vectorise_cpu_s,omitempty"`

	PathsMin  int           `json:"paths_min,omitempty"`
	PathsMean float64       `json:"paths_mean,omitempty"`
	PathsMax  int           `json:"paths_max,omitempty"`
	Churn     *ChurnSummary `json:"churn,omitempty"`
}

// Vector reports whether the run is a vectorisation.
func (r Run) Vector() bool { return r.Family == "vtracer" }

// ParseResults reads a results file and checks its schema.
func ParseResults(b []byte) (*Results, error) {
	var r Results
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, fmt.Errorf("results: %w", err)
	}
	if r.Schema != SchemaVersion {
		return nil, fmt.Errorf("results: schema %d, this program reads %d", r.Schema, SchemaVersion)
	}
	if len(r.Runs) == 0 {
		return nil, errors.New("results: no runs")
	}
	for _, run := range r.Runs {
		if run.Frames <= 0 {
			return nil, fmt.Errorf("results: run %s/%s has no frames", run.Clip, run.Variant)
		}
	}
	return &r, nil
}
