package acceptance_test

import (
	"os/exec"
	"testing"
)

func BenchmarkVersionProcess(b *testing.B) {
	dir := b.TempDir()
	env := isolatedEnv(dir)
	for b.Loop() {
		cmd := exec.CommandContext(b.Context(), binary, "version")
		cmd.Dir, cmd.Env = dir, env
		if err := cmd.Run(); err != nil {
			b.Fatal(err)
		}
	}
}
