//go:build unix

package acceptance_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"time"
)

// offlineCommand applies the same macOS CI policy to direct commands and
// real-shell callbacks. Linux CI isolates the entire test step.
func offlineCommand(ctx context.Context, program string, args ...string) *exec.Cmd {
	if runtime.GOOS == "darwin" && os.Getenv("CI") != "" {
		// macOS blocks access but skips the attempt assertion. A child
		// can ignore a sandbox denial. Linux CI traces shell probes.
		args = append([]string{"-p", `(version 1)(allow default)(deny network*)(deny file-read* file-write* (regex #"/registry[.]db$"))`, program}, args...)
		program = "/usr/bin/sandbox-exec"
	}
	cmd := exec.CommandContext(ctx, program, args...)
	// Cancel the shell, tracer and any callbacks still in their group.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	cmd.WaitDelay = 2 * time.Second
	return cmd
}
