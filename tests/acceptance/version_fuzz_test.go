package acceptance_test

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

// FuzzVersionArgument checks that one extra argument preserves JSON and stream isolation.
func FuzzVersionArgument(f *testing.F) {
	binary := buildBinary(f)

	f.Add("extra")
	f.Add("--help")
	f.Add("--")
	f.Add("--json")
	f.Add("--bad")
	f.Fuzz(func(t *testing.T, arg string) {
		if !utf8.ValidString(arg) || strings.ContainsRune(arg, 0) || len(arg) > 1024 {
			t.Skip()
		}
		stdout, stderr, code := run(t, binary, "--json", "version", arg)
		wantCode, wantOutcome := 2, "invalid"
		switch arg {
		case "--", "-h", "--help":
			wantCode, wantOutcome = 0, "ok"
		}

		var result struct{ Outcome string }
		if err := json.Unmarshal([]byte(stdout), &result); err != nil || stderr != "" || code != wantCode || result.Outcome != wantOutcome {
			t.Fatalf("exit %d stdout %q stderr %q", code, stdout, stderr)
		}
	})
}
