package acceptance_test

import (
	"errors"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
)

// TestMissingRegistryGuard checks that an ignored lookup still stops the
// process. A normal false result from test -e would leave the probe alive.
func TestMissingRegistryGuard(t *testing.T) {
	home := t.TempDir()
	missingRegistry(t, home)

	cmd := offlineCommand(t.Context(), "/bin/test", "-e", filepath.Join(home, "registry.db"))
	err := cmd.Run()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
		t.Fatalf("expected sandbox to kill the lookup, got %v", err)
	}
}
