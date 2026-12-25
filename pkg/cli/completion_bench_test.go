package cli_test

import (
	"io"
	"testing"

	"github.com/madflojo/unfinished/pkg/cli"
)

// BenchmarkCompleteFlag measures one local lookup without shell startup.
func BenchmarkCompleteFlag(b *testing.B) {
	args := []string{"__completeNoDesc", "version", "--j"}

	for b.Loop() {
		if code := cli.RunLocal(args, "dev", io.Discard, io.Discard); code != 0 {
			b.Fatal(code)
		}
	}
}
