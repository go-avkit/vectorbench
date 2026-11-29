package bench

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	rePSNR = regexp.MustCompile(`average:([0-9.]+|inf)`)
	reVMAF = regexp.MustCompile(`VMAF score: ([0-9.]+)`)
)

// PSNRInf stands for an infinite PSNR (identical frames) in the results.
const PSNRInf = 999

// ParsePSNR extracts the average PSNR from ffmpeg's psnr filter summary.
func ParsePSNR(log string) (float64, error) {
	m := rePSNR.FindAllStringSubmatch(log, -1)
	if len(m) == 0 {
		return 0, errors.New("no PSNR summary in ffmpeg output")
	}
	v := m[len(m)-1][1]
	if v == "inf" {
		return PSNRInf, nil
	}
	return strconv.ParseFloat(v, 64)
}

// ParseVMAF extracts the pooled VMAF score from ffmpeg's libvmaf output.
func ParseVMAF(log string) (float64, error) {
	m := reVMAF.FindStringSubmatch(log)
	if m == nil {
		return 0, errors.New("no VMAF score in ffmpeg output")
	}
	return strconv.ParseFloat(m[1], 64)
}

// ParseProcLoadavg reads the one-minute load from /proc/loadavg
// ("2.97 1.94 1.41 5/3246 629059").
func ParseProcLoadavg(s string) (float64, error) {
	f := strings.Fields(s)
	if len(f) < 3 {
		return 0, fmt.Errorf("loadavg: %q", s)
	}
	return parseLoad(f[0])
}

// ParseSysctlLoadavg reads the one-minute load from `sysctl -n vm.loadavg`
// ("{ 76.09 41.78 25.36 }").
func ParseSysctlLoadavg(s string) (float64, error) {
	f := strings.Fields(strings.Trim(strings.TrimSpace(s), "{}"))
	if len(f) < 3 {
		return 0, fmt.Errorf("loadavg: %q", s)
	}
	return parseLoad(f[0])
}

func parseLoad(s string) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v < 0 || v != v {
		return 0, fmt.Errorf("loadavg: bad value %q", s)
	}
	return v, nil
}

// ParseVersionLine returns the first non-empty line of a tool's version
// output, trimmed and cut to 200 bytes (a version line is data for a result
// file, not something to trust).
func ParseVersionLine(out string) string {
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			if len(l) > 200 {
				l = l[:200]
			}
			return l
		}
	}
	return ""
}
