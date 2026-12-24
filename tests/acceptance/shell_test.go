package acceptance_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestShellCompletion loads real scripts without an interactive editor.
// Supply Bash's cursor state and capture Zsh's candidates before display.
func TestShellCompletion(t *testing.T) {
	binary := buildBinary(t)
	for _, tc := range []struct {
		shell, program string
		args           []string
	}{
		{"bash", "bash", []string{"--noprofile", "--norc", "-c", `
source ./script || exit 1
# Bash 4+ only permits the compopt builtin during interactive completion.
compopt() { :; }
_init_completion() { words=(unfinished version --j); cword=2; cur=--j; prev=version; }
__start_unfinished
echo "${COMPREPLY[*]}"`}},
		{"zsh", "zsh", []string{"-f", "-c", `
autoload -Uz compinit && compinit -D || exit 1
source ./script || exit 1
words=(unfinished version --j)
CURRENT=3
_describe() { echo "$completions" }
_unfinished`}},
		{"fish", "fish", []string{"--no-config", "-c", `
source ./script; or exit 1
complete -C "unfinished version --j"`}},
		{"powershell", "pwsh", []string{"-NoProfile", "-NonInteractive", "-Command", `
$ErrorActionPreference = "Stop"
Get-Content ./script -Raw | Invoke-Expression
$line = "unfinished version --j"
(TabExpansion2 $line $line.Length).CompletionMatches.CompletionText`}},
	} {
		t.Run(tc.shell, func(t *testing.T) {
			path, err := exec.LookPath(tc.program)
			if errors.Is(err, exec.ErrNotFound) {
				t.Skipf("%s unavailable on PATH", tc.program)
			}
			if err != nil {
				t.Fatal(err)
			}
			script, diag, code := run(t, binary, "completion", tc.shell)
			if code != 0 || diag != "" {
				t.Fatalf("generate script: exit %d stderr %q", code, diag)
			}
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "script"), []byte(script), 0o600); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, path, tc.args...)
			cmd.Dir = dir
			cmd.Env = append(isolatedEnv(dir),
				"POWERSHELL_TELEMETRY_OPTOUT=1",
				"PATH="+filepath.Dir(binary)+string(os.PathListSeparator)+os.Getenv("PATH"),
			)
			out, err := cmd.CombinedOutput()
			if err != nil || strings.TrimSpace(string(out)) != "--json" {
				t.Fatalf("complete version --j: %v, output %q", err, out)
			}
		})
	}
}
