package cli_test

import (
	"io"
	"testing"

	"github.com/madflojo/unfinished/pkg/cli"
)

// BenchmarkCompleteFlag measures one local lookup without shell startup.
func BenchmarkCompleteFlag(b *testing.B) {
	args := []string{"__completeNoDesc", "version", "--j"}

	cmd := cli.New(cli.Config{Version: "dev", Stdout: io.Discard, Stderr: io.Discard})

	for b.Loop() {
		if code := cmd.Run(args); code != 0 {
			b.Fatal(code)
		}
	}
}
