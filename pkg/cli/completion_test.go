package cli_test

import (
	"bytes"
	"testing"

	"github.com/madflojo/unfinished/pkg/cli"
)

// TestSuggestions checks Cobra's no-description protocol. Directive 4
// suppresses file suggestions even when no commands or flags match.
func TestSuggestions(t *testing.T) {
	for _, tc := range []struct {
		name  string
		words []string
		want  string
	}{
		{"command", []string{"ver"}, "version"},
		{"shell", []string{"completion", "ba"}, "bash"},
		{"help target", []string{"help", "comp"}, "completion"},
		{"flag", []string{"version", "--j"}, "--json"},
		{"long help", []string{"version", "--help", "--"}, "--json"},
		{"short help", []string{"version", "-h", "--"}, "--json"},
		{"help format prefix", []string{"--help", "--j"}, "--json"},
		{"help with format", []string{"version", "--json", "-h", "--"}, ""},
		{"help unrelated prefix", []string{"version", "--help", "--h"}, ""},
		{"help invalid target", []string{"secret", "--help", "--"}, ""},
		{"duplicate help", []string{"version", "-h", "--help", "--"}, ""},
		{"assigned help", []string{"version", "--help=false", "--"}, ""},
		{"assigned json", []string{"version", "--json=false", "--"}, ""},
		{"format selected", []string{"--json", "version", "--"}, "--help"},
		{"no repeated flag", []string{"version", "--json", "--j"}, ""},
		{"no files", []string{"version", ""}, ""},
		{"unknown command", []string{"secret", "--"}, ""},
		{"unexpected argument", []string{"version", "secret", "--"}, ""},
		{"unknown flag", []string{"version", "--secret", ""}, ""},
		{"assigned value", []string{"--secret=value"}, ""},
		{"separator", []string{"--", "--j"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, diag bytes.Buffer

			cmd := cli.New(cli.Config{Version: "dev", Stdout: &out, Stderr: &diag})

			code := cmd.Run(append([]string{"__completeNoDesc"}, tc.words...))

			want := tc.want
			if want != "" {
				want += "\n"
			}

			if out.String() != want+":4\n" || code != 0 || diag.Len() != 0 {
				t.Errorf("exit %d stdout %q stderr %q", code, out.String(), diag.String())
			}
		})
	}
}
