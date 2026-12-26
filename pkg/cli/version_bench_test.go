package cli_test

import (
	"io"
	"testing"

	"github.com/madflojo/unfinished/pkg/cli"
)

// BenchmarkVersion measures in-process JSON formatting and command dispatch.
func BenchmarkVersion(b *testing.B) {
	cmd := cli.New(cli.Config{Version: "dev", Stdout: io.Discard, Stderr: io.Discard})

	for b.Loop() {
		if cmd.Run([]string{"version", "--json"}) != 0 {
			b.Fatal("version failed")
		}
	}
}
