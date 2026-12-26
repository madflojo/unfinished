package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/madflojo/unfinished/pkg/cli"
)

// FuzzCompletion ensures malformed words cannot add private suggestions.
func FuzzCompletion(f *testing.F) {
	for _, word := range []string{"version", "help", "--json", "--unknown", "--", "completion", "--json=secret", ""} {
		f.Add(word)
	}

	f.Fuzz(func(t *testing.T, word string) {
		var out, diag bytes.Buffer

		cmd := cli.New(cli.Config{Version: "dev", Stdout: &out, Stderr: &diag})

		code := cmd.Run([]string{"__completeNoDesc", word, "--"})

		if code != 0 || diag.Len() != 0 || !strings.HasSuffix(out.String(), ":4\n") {
			t.Fatalf("exit %d stdout %q stderr %q", code, out.String(), diag.String())
		}

		for line := range strings.Lines(out.String()) {
			switch line {
			case "--help\n", "--json\n", ":4\n":
			default:
				t.Fatalf("unexpected suggestion %q", line)
			}
		}
	})
}
