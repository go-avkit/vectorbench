package bench

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// ExecResult is what running a program produced: its combined output (the
// last 256 KiB of it) and what it cost.
type ExecResult struct {
	Out  string
	Wall time.Duration
	CPU  time.Duration // user plus system time of the process
}

// Executor runs programs. The real one is OSExec; tests substitute a fake, so
// the orchestration is tested without ffmpeg.
type Executor interface {
	Run(ctx context.Context, name string, args ...string) (ExecResult, error)
}

// OSExec runs real processes with stdin closed.
type OSExec struct{}

const tailLimit = 256 << 10

// tail keeps the last tailLimit bytes written to it.
type tail struct{ buf []byte }

func (t *tail) Write(p []byte) (int, error) {
	t.buf = append(t.buf, p...)
	if len(t.buf) > 2*tailLimit {
		t.buf = append([]byte(nil), t.buf[len(t.buf)-tailLimit:]...)
	}
	return len(p), nil
}

func (t *tail) String() string {
	if len(t.buf) > tailLimit {
		return string(t.buf[len(t.buf)-tailLimit:])
	}
	return string(t.buf)
}

// Run implements Executor.
func (OSExec) Run(ctx context.Context, name string, args ...string) (ExecResult, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = nil
	var t tail
	cmd.Stdout, cmd.Stderr = &t, &t
	start := time.Now()
	err := cmd.Run()
	res := ExecResult{Out: t.String(), Wall: time.Since(start)}
	if cmd.ProcessState != nil {
		res.CPU = cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()
	}
	if err != nil {
		msg := res.Out
		if len(msg) > 1500 {
			msg = msg[len(msg)-1500:]
		}
		return res, fmt.Errorf("%s %s: %w\n%s", name, strings.Join(args, " "), err, bytes.TrimSpace([]byte(msg)))
	}
	return res, nil
}
