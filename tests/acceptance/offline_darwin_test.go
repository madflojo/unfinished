package acceptance_test

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// TestMissingRegistryGuard checks that an ignored lookup still stops the
// process. A normal false result from test -e would leave the probe alive.
func TestMissingRegistryGuard(t *testing.T) {
	home := t.TempDir()
	missingRegistry(t, home)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	cmd := offlineCommand(ctx, "/bin/test", "-e", filepath.Join(home, "registry.db"))
	cmd.Env = isolatedEnv(home)

	err := cmd.Run()

	if ctx.Err() != nil {
		t.Fatalf("registry probe canceled before confirming sandbox denial: %v", ctx.Err())
	}

	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
		t.Fatalf("expected sandbox to kill the lookup, got %v", err)
	}
}
