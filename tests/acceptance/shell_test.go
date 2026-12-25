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

	states := []string{"absent", "seeded"}
	if runtime.GOOS == "darwin" {
		states = append(states, "missing-target")
	}

	for _, tc := range []struct {
		shell, program string
		args           []string
	}{
		{"bash", "bash", []string{"--noprofile", "--norc", "-c", `
source ./script || exit 1
[[ $(complete -p unfinished) == *" -F __start_unfinished unfinished" ]] || exit 1
# Bash 4+ only permits the compopt builtin during interactive completion.
compopt() { :; }
_init_completion() { words=(unfinished ver); cword=1; cur=ver; prev=unfinished; }
__start_unfinished
echo "${COMPREPLY[*]}"
_init_completion() { words=(unfinished version --j); cword=2; cur=--j; prev=version; }
__start_unfinished
echo "${COMPREPLY[*]}"`}},
		{"zsh", "zsh", []string{"-f", "-c", `
# Ignore insecure completion directories instead of prompting on a headless runner.
autoload -Uz compinit && compinit -i -D || exit 1
source ./script || exit 1
[[ ${_comps[unfinished]} == _unfinished ]] || exit 1
_describe() { echo "$completions" }
words=(unfinished ver)
CURRENT=2
_unfinished
words=(unfinished version --j)
CURRENT=3
_unfinished`}},
		{"fish", "fish", []string{"--no-config", "-c", `
source ./script; or exit 1
complete -C "unfinished ver"
complete -C "unfinished version --j"`}},
		{"powershell", "pwsh", []string{"-NoProfile", "-NonInteractive", "-Command", `
$ErrorActionPreference = "Stop"
Get-Content ./script -Raw | Invoke-Expression
$line = "unfinished ver"
(TabExpansion2 $line $line.Length).CompletionMatches.CompletionText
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

			for _, state := range states {
				t.Run(state, func(t *testing.T) {
					// Keep the registry outside the working directory. Fish
					// inspects nearby filenames while completing flags.
					dir, home := t.TempDir(), t.TempDir()

					// Until the registry has a schema, use a nonempty file with a private marker.
					switch state {
					case "missing-target":
						missingRegistry(t, home)
					case "seeded":
						if err := os.WriteFile(filepath.Join(home, "registry.db"), []byte("private-objective"), 0o600); err != nil {
							t.Fatal(err)
						}
					}

					script := shellOutput(t, dir, home, binary, binary, "completion", tc.shell)
					if err := os.WriteFile(filepath.Join(dir, "script"), script, 0o600); err != nil {
						t.Fatal(err)
					}

					out := shellOutput(t, dir, home, binary, path, tc.args...)

					command, flag, _ := strings.Cut(string(out), "\n")
					if strings.TrimSpace(command) != "version" || strings.TrimSpace(flag) != "--json" {
						t.Fatalf("expected version and --json, got %q", out)
					}
				})
			}
		})
	}
}

// missingRegistry gives the sandbox a link to intercept even though the
// registry itself is absent. A bare missing path can bypass the sandbox.
func missingRegistry(t *testing.T, home string) {
	t.Helper()

	path := filepath.Join(home, "registry.db")
	if err := os.Symlink("missing", path); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected missing registry target, got %v", err)
	}
}

// shellOutput runs both generation and completion in the same isolated home.
// Linux CI runs in an empty network namespace. Trace descendants there so
// ignored registry reads and failed network calls also fail the test.
func shellOutput(t *testing.T, dir, home, binary, program string, args ...string) []byte {
	t.Helper()

	// Script generation has the same deadline as other direct CLI calls.
	timeout := 30 * time.Second
	if program == binary {
		timeout = 10 * time.Second
	}

	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()

	var trace string
	if os.Getenv("CI") != "" && runtime.GOOS == "linux" {
		trace = filepath.Join(t.TempDir(), "calls")
		args = append([]string{"-qq", "-f", "-Y", "-s", "4096", "-e", "trace=%file,%network", "-o", trace, "--", program}, args...)
		program = "strace"
	}

	cmd := offlineCommand(ctx, program, args...)
	cmd.Dir = dir
	cmd.Env = append(isolatedEnv(home),
		"POWERSHELL_TELEMETRY_OPTOUT=1",
		"PATH="+filepath.Dir(binary)+string(os.PathListSeparator)+os.Getenv("PATH"),
	)

	var diag bytes.Buffer
	cmd.Stderr = &diag

	out, err := cmd.Output()

	if ctx.Err() != nil {
		t.Fatal(ctx.Err())
	}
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
			if forbiddenAccess(line) {
				t.Fatalf("unexpected access: %s", line)
			}
		}
	}

	return out
}

// strace -Y prints PID<comm> even for complete calls. The process name
// <unfinished> differs from the interruption marker <unfinished ...>.
// PowerShell probes IPv6 support, so only flag socket creation by our CLI.
func forbiddenAccess(line string) bool {
	socket := strings.Contains(line, "<unfinished>") && strings.Contains(line, "socket(AF_INET")

	return socket || strings.Contains(line, "registry.db") || strings.Contains(line, "sa_family=AF_INET")
}

func TestForbiddenAccess(t *testing.T) {
	for _, tc := range []struct {
		line string
		want bool
	}{
		{"211<unfinished> socket(AF_INET, SOCK_DGRAM, IPPROTO_IP) = 4", true},
		{"212<unfinished> socket(AF_INET6, SOCK_STREAM, 0 <unfinished ...>", true},
		{"213<pwsh> socket(AF_INET6, SOCK_DGRAM, 0 <unfinished ...>", false},
		{"214<bash> connect(3, {sa_family=AF_INET6}, 28) = -1", true},
		{`215<fish> openat(AT_FDCWD, "/tmp/registry.db", O_RDONLY) = -1`, true},
	} {
		if got := forbiddenAccess(tc.line); got != tc.want {
			t.Errorf("forbiddenAccess(%q) = %v, want %v", tc.line, got, tc.want)
		}
	}
}
