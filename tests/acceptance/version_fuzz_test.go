package acceptance_test

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

func FuzzVersionArgument(f *testing.F) {
	f.Add("extra")
	f.Add("--json")
	f.Add("--bad")
	f.Fuzz(func(t *testing.T, arg string) {
		if !utf8.ValidString(arg) || strings.ContainsRune(arg, 0) || len(arg) > 1024 {
			t.Skip()
		}
		stdout, stderr, code := run(t, "--json", "version", arg)
		if !json.Valid([]byte(stdout)) || stderr != "" || (code != 0 && code != 2) {
			t.Fatalf("exit %d stdout %q stderr %q", code, stdout, stderr)
		}
	})
}
