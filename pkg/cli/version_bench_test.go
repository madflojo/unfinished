package cli_test

import (
	"io"
	"testing"

	"github.com/madflojo/unfinished/pkg/cli"
)

// BenchmarkVersion measures in-process JSON formatting and command dispatch.
func BenchmarkVersion(b *testing.B) {
	for b.Loop() {
		if cli.RunLocal([]string{"version", "--json"}, "dev", io.Discard, io.Discard) != 0 {
			b.Fatal("version failed")
		}
	}
}
