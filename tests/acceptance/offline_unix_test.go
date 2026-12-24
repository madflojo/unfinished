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
		// Stop denied reads of the seeded registry and outbound IP calls.
		// Missing paths can return ENOENT before the policy runs. Deny
		// other network operations without killing local PowerShell IPC.
		const profile = `(version 1)
(allow default)
(deny network*)
(deny network-outbound (remote ip) (with send-signal SIGKILL))
(deny file-read* file-write* (with send-signal SIGKILL) (regex #"/registry[.]db$"))`
		args = append([]string{"-p", profile, program}, args...)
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
