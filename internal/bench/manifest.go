package bench

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// PinFrames is the number of frames whose SHA-256 the manifest pins. A run
// uses the first n <= PinFrames of them.
const PinFrames = 24

//go:embed clips.json
var clipsJSON []byte

//go:embed tools.json
var toolsJSON []byte

// Clip is one test sequence, fetched from Xiph by URL, never committed.
type Clip struct {
	Name   string  `json:"name"`
	Class  string  `json:"class"` // cartoon, anime, screen, natural
	Desc   string  `json:"desc"`
	URL    string  `json:"url"`
	FPS    float64 `json:"fps"`
	SHA256 string  `json:"sha256"` // of the header and the first PinFrames frames
}

// ToolPin is the version a tool must report. Only the tools whose output is
// the subject of the comparison are pinned (VTracer, resvg); the encoders and
// ffmpeg differ by platform and are recorded in every result instead.
type ToolPin struct {
	Name    string `json:"name"`
	Version string `json:"version"` // substring of the tool's version output
	Source  string `json:"source"`  // how to get exactly this version
}

// Manifest loads the embedded clip list.
func Manifest() ([]Clip, error) {
	return ParseManifest(clipsJSON)
}

// ParseManifest reads a clip list and refuses anything the downloader could
// misuse: duplicate names, names that are not plain file names, non-https URLs.
func ParseManifest(b []byte) ([]Clip, error) {
	var cs []Clip
	if err := json.Unmarshal(b, &cs); err != nil {
		return nil, fmt.Errorf("clips manifest: %w", err)
	}
	seen := map[string]bool{}
	for _, c := range cs {
		if c.Name == "" || strings.ContainsAny(c.Name, `/\.`) || seen[c.Name] {
			return nil, fmt.Errorf("clips manifest: bad or duplicate name %q", c.Name)
		}
		seen[c.Name] = true
		if !strings.HasPrefix(c.URL, "https://") {
			return nil, fmt.Errorf("clips manifest: %s: URL must be https", c.Name)
		}
		if c.FPS <= 0 {
			return nil, fmt.Errorf("clips manifest: %s: no frame rate", c.Name)
		}
		switch c.Class {
		case "cartoon", "anime", "screen", "natural":
		default:
			return nil, fmt.Errorf("clips manifest: %s: unknown class %q", c.Name, c.Class)
		}
	}
	if len(cs) == 0 {
		return nil, errors.New("clips manifest: empty")
	}
	return cs, nil
}

// ToolPins loads the embedded tool pins.
func ToolPins() ([]ToolPin, error) { return ParseToolPins(toolsJSON) }

// ParseToolPins reads a tool pin list.
func ParseToolPins(b []byte) ([]ToolPin, error) {
	var ps []ToolPin
	if err := json.Unmarshal(b, &ps); err != nil {
		return nil, fmt.Errorf("tools pins: %w", err)
	}
	return ps, nil
}
