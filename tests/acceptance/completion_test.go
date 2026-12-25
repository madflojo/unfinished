package acceptance_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestCompletion(t *testing.T) {
	binary := buildBinary(t)

	for _, tc := range []struct{ shell, marker string }{
		{"bash", "__start_unfinished"},
		{"zsh", "#compdef unfinished"},
		{"fish", "complete -c unfinished"},
		{"powershell", "Register-ArgumentCompleter"},
	} {
		t.Run(tc.shell, func(t *testing.T) {
			script, diag, code := run(t, binary, "completion", tc.shell)

			if code != 0 || diag != "" || !strings.Contains(script, tc.marker) || !strings.Contains(script, "__completeNoDesc") {
				t.Fatalf("missing completion script or callback, exit %d stderr %q", code, diag)
			}

			dir := t.TempDir()
			out := shellOutput(t, dir, dir, binary, binary, "--json", "completion", tc.shell)

			var result struct{ Text string }
			if json.Unmarshal(out, &result) != nil || result.Text+"\n" != script {
				t.Error("JSON script differs from plain output")
			}

			if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
				t.Fatalf("unexpected completion files %v, error %v", files, err)
			}
		})
	}

	for _, args := range [][]string{
		{"completion"},
		{"completion", "unknown"},
		{"completion", "bash", "fish"},
	} {
		out, diag, code := run(t, binary, args...)

		if code != 2 || out != "" || diag == "" {
			t.Errorf("%q: exit %d stderr %q", args, code, diag)
		}
	}
}

// TestCompletionCallback checks real process streams, including diagnostics
// that a parser might write directly to stderr on malformed input.
func TestCompletionCallback(t *testing.T) {
	binary := buildBinary(t)

	for _, tc := range []struct{ word, want string }{
		{"version", "--json\n:4\n"},
		{"--json", ":4\n"},
		{"private", ":4\n"},
		{"--bad=private", ":4\n"},
	} {
		out, diag, code := run(t, binary, "__completeNoDesc", tc.word, "--j")

		if code != 0 || diag != "" || out != tc.want {
			t.Errorf("%q: exit %d stdout %q stderr %q", tc.word, code, out, diag)
		}
	}
}

func TestCompletionHelp(t *testing.T) {
	binary := buildBinary(t)
	out, diag, code := run(t, binary, "__completeNoDesc", "completion", "bash", "--h")

	if code != 0 || diag != "" || out != "--help\n:4\n" {
		t.Fatalf("exit %d stdout %q stderr %q", code, out, diag)
	}

	for _, tc := range []struct {
		args []string
		code int
	}{
		{[]string{"completion", "bash", "--help"}, 0},
		{[]string{"completion", "unknown", "--help"}, 2},
		{[]string{"completion", "bash", "fish", "--help"}, 2},
	} {
		out, diag, code := run(t, binary, tc.args...)

		if code != tc.code || (code == 0 && (!strings.Contains(out, "completion SHELL") || diag != "")) || (code != 0 && (out != "" || diag == "")) {
			t.Errorf("%q: exit %d stdout %q stderr %q", tc.args, code, out, diag)
		}
	}
}
