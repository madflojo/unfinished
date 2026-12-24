package acceptance_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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
[[ $(complete -p unfinished) == *" -F __start_unfinished unfinished" ]] || exit 1
# Bash 4+ only permits the compopt builtin during interactive completion.
compopt() { :; }
_init_completion() { words=(unfinished version --j); cword=2; cur=--j; prev=version; }
__start_unfinished
echo "${COMPREPLY[*]}"`}},
		{"zsh", "zsh", []string{"-f", "-c", `
# Ignore insecure completion directories instead of prompting on a headless runner.
autoload -Uz compinit && compinit -i -D || exit 1
source ./script || exit 1
[[ ${_comps[unfinished]} == _unfinished ]] || exit 1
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
			if errors.Is(err, exec.ErrNotFound) && os.Getenv("CI") == "" {
				t.Skipf("%s unavailable on PATH", tc.program)
			}
			if err != nil {
				t.Fatal(err)
			}
			for _, state := range []string{"absent", "seeded"} {
				t.Run(state, func(t *testing.T) {
					// Keep the registry outside the working directory. Fish
					// inspects nearby filenames while completing flags.
					dir, home := t.TempDir(), t.TempDir()
					// Until the registry has a schema, use a nonempty file with a private marker.
					if state == "seeded" {
						if err := os.WriteFile(filepath.Join(home, "registry.db"), []byte("private-objective"), 0o600); err != nil {
							t.Fatal(err)
						}
					}
					script := shellOutput(t, dir, home, binary, binary, "completion", tc.shell)
					if err := os.WriteFile(filepath.Join(dir, "script"), script, 0o600); err != nil {
						t.Fatal(err)
					}
					out := shellOutput(t, dir, home, binary, path, tc.args...)
					if strings.TrimSpace(string(out)) != "--json" {
						t.Fatalf("complete version --j: output %q", out)
					}
				})
			}
		})
	}
}

// shellOutput runs both generation and completion in the same isolated home.
// Linux CI runs in an empty network namespace. Trace descendants there so
// ignored registry reads and failed network calls also fail the test.
func shellOutput(t *testing.T, dir, home, binary, program string, args ...string) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	var trace string
	if os.Getenv("CI") != "" {
		switch runtime.GOOS {
		case "linux":
			trace = filepath.Join(t.TempDir(), "calls")
			args = append([]string{"-qq", "-f", "-Y", "-s", "4096", "-e", "trace=%file,%network", "-o", trace, "--", program}, args...)
			program = "strace"
		case "darwin":
			// macOS blocks access but skips the attempt assertion. A child
			// can ignore a sandbox denial. Linux CI checks the actual calls.
			args = append([]string{"-p", `(version 1)(allow default)(deny network*)(deny file-read* file-write* (regex #"/registry[.]db$"))`, program}, args...)
			program = "/usr/bin/sandbox-exec"
		}
	}
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.WaitDelay = 2 * time.Second
	cmd.Dir = dir
	cmd.Env = append(isolatedEnv(home),
		"POWERSHELL_TELEMETRY_OPTOUT=1",
		"PATH="+filepath.Dir(binary)+string(os.PathListSeparator)+os.Getenv("PATH"),
	)
	var diag bytes.Buffer
	cmd.Stderr = &diag
	out, err := cmd.Output()
	if err != nil || diag.Len() != 0 {
		t.Fatalf("%s: %v stderr %q", program, err, diag.String())
	}
	if trace != "" {
		data, err := os.ReadFile(trace)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(data, []byte(`execve("`+binary+`"`)) {
			t.Fatal("missing unfinished invocation in trace")
		}
		for line := range strings.Lines(string(data)) {
			// PowerShell probes IPv6 support at startup. Check socket
			// creation for unfinished and address use for all processes.
			socket := strings.Contains(line, "<unfinished>") && strings.Contains(line, "socket(AF_INET")
			if socket || strings.Contains(line, "registry.db") || strings.Contains(line, "sa_family=AF_INET") {
				t.Fatalf("unexpected access: %s", line)
			}
		}
	}
	return out
}
