package cli_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/madflojo/unfinished/pkg/cli"
)

// FuzzJSON checks that even malformed arguments produce one JSON result and no diagnostics.
func FuzzJSON(f *testing.F) {
	for _, s := range []string{"version", "--bad", "--json", "--help", "--", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, arg string) {
		var out, diag bytes.Buffer
		cmd := cli.New(cli.Config{Version: "dev", Stdout: &out, Stderr: &diag})

		code := cmd.Run([]string{"--json", arg})
		if (code != 0 && code != 2) || diag.Len() != 0 || !json.Valid(out.Bytes()) || bytes.Count(out.Bytes(), []byte{'\n'}) != 1 {
			t.Fatalf("exit %d stdout %q stderr %q", code, out.String(), diag.String())
		}
	})
}
