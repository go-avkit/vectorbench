package bench

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
)

// SystemLoad reads the one-minute load average: /proc/loadavg on Linux,
// `sysctl -n vm.loadavg` on macOS and the BSDs. Elsewhere it is an error, and a
// run then needs an explicit load waiver.
func SystemLoad() (float64, error) {
	return loadFor(runtime.GOOS, os.ReadFile, func() ([]byte, error) {
		return exec.Command("sysctl", "-n", "vm.loadavg").Output()
	})
}

// loadFor is SystemLoad with the operating system and its two sources passed in.
func loadFor(goos string, readFile func(string) ([]byte, error), sysctl func() ([]byte, error)) (float64, error) {
	switch goos {
	case "linux":
		b, err := readFile("/proc/loadavg")
		if err != nil {
			return 0, err
		}
		return ParseProcLoadavg(string(b))
	case "darwin", "freebsd", "netbsd", "openbsd":
		out, err := sysctl()
		if err != nil {
			return 0, err
		}
		return ParseSysctlLoadavg(string(out))
	}
	return 0, errors.New("no load average source on " + goos)
}
