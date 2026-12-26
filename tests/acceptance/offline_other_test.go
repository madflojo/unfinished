//go:build !unix

package acceptance_test

import (
	"context"
	"os/exec"
	"time"
)

// Outside Unix, cancellation stops the direct child and bounds pipe cleanup.
func offlineCommand(ctx context.Context, program string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.WaitDelay = 2 * time.Second
	return cmd
}
