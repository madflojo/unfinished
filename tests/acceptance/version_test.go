// Package acceptance_test exercises the built command through process streams.
package acceptance_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// buildBinary builds once for the calling test, benchmark or fuzz target.
// The testing package removes the executable after all its subtests finish.
func buildBinary(t testing.TB) string {
	t.Helper()

	binary := filepath.Join(t.TempDir(), "unfinished")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}

	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".")
	build.Dir = "../.."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build unfinished: %v\n%s", err, output)
	}

	return binary
}

// isolatedEnv excludes host credentials and confines user data to dir.
func isolatedEnv(dir string) []string {
	return []string{
		"HOME=" + dir, "USERPROFILE=" + dir,
		"XDG_CONFIG_HOME=" + dir, "XDG_DATA_HOME=" + dir,
		"UNFINISHED_REGISTRY=" + filepath.Join(dir, "registry.db"),
	}
}

// run executes a local command outside the checkout and checks for stray files.
func run(t testing.TB, binary string, args ...string) (string, string, int) {
	t.Helper()
	return runWithInput(t, binary, nil, args...)
}

// runWithInput passes redirected input directly to the child process.
func runWithInput(t testing.TB, binary string, input *os.File, args ...string) (string, string, int) {
	t.Helper()
	dir := t.TempDir()

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, binary, args...)
	if input != nil {
		cmd.Stdin = input
	}
	cmd.Dir = dir
	cmd.Env = isolatedEnv(dir)

	var out, diag bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &diag

	err := cmd.Run()

	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	if ctx.Err() != nil {
		t.Fatal(ctx.Err())
	}

	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 0 {
		t.Fatalf("unexpected filesystem effects: %v, %v", files, err)
	}

	return out.String(), diag.String(), cmd.ProcessState.ExitCode()
}

// TestVersion checks the public output and exit status outside a checkout.
func TestVersion(t *testing.T) {
	binary := buildBinary(t)

	const text = "unfinished dev (text, JSON v1)"
	const result = `{"v":1,"outcome":"ok","write":"none","text":"` + text + `"}` + "\n"
	const invalid = `{"v":1,"outcome":"invalid","write":"none","error":{"code":"invalid_arguments","retry":"after_fix","action":"help"}}` + "\n"
	for _, tc := range []struct {
		name           string
		args           []string
		stdout, stderr string
		code           int
	}{
		{"text", []string{"version"}, text + "\n", "", 0},
		{"json", []string{"version", "--json"}, result, "", 0},
		{"global", []string{"--json", "version"}, result, "", 0},
		{"assigned JSON flag", []string{"version", "--json=false"}, `{"v":1,"outcome":"invalid","write":"none","error":{"code":"invalid_arguments","retry":"after_fix","action":"help","field":"json","suggestion":"Use --json without a value."}}` + "\n", "", 2},
		{"unexpected argument", []string{"version", "extra"}, "", "Invalid arguments. Run unfinished --help.\n", 2},
		{"unexpected flag", []string{"version", "--bad", "--json"}, invalid, "", 2},
		{"go test flag", []string{"version", "-test.v", "--json"}, invalid, "", 2},
		{"unexpected command", []string{"invalid", "--json"}, invalid, "", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stdout, stderr, code := run(t, binary, tc.args...)
			if stdout != tc.stdout || stderr != tc.stderr || code != tc.code {
				t.Fatalf("exit %d stdout %q stderr %q", code, stdout, stderr)
			}
		})
	}
}

// TestBrokenPipe checks that a closed reader produces exit 1 instead of a signal.
func TestBrokenPipe(t *testing.T) {
	binary := buildBinary(t)

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := writer.Close(); err != nil {
			t.Error(err)
		}
	})

	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, binary, "version", "--json")
	cmd.Dir = t.TempDir()
	cmd.Env = isolatedEnv(cmd.Dir)
	cmd.Stdout = writer

	var exit *exec.ExitError
	if err := cmd.Run(); !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("expected exit 1 on closed pipe, got %v", err)
	}
}

// TestHelp checks the usage for each command and compares both output formats.
func TestHelp(t *testing.T) {
	binary := buildBinary(t)

	for _, tc := range []struct {
		name  string
		args  []string
		usage string
	}{
		{"bare", nil, "unfinished [command]"},
		{"root", []string{"--help"}, "unfinished [command]"},
		{"help command", []string{"help", "version"}, "unfinished version [flags]"},
		{"help command with flag", []string{"help", "version", "-h"}, "unfinished version [flags]"},
		{"help flag", []string{"version", "-h"}, "unfinished version [flags]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text, diag, code := run(t, binary, tc.args...)
			if code != 0 || diag != "" {
				t.Fatalf("text exit %d, stderr %q", code, diag)
			}
			for _, phrase := range []string{tc.usage, "unfinished version --json", "default", "network", "registry"} {
				if !strings.Contains(text, phrase) {
					t.Errorf("missing %q in %q", phrase, text)
				}
			}

			args := append([]string{"--json"}, tc.args...)
			out, diag, code := run(t, binary, args...)
			var result struct {
				V                    int
				Outcome, Write, Text string
			}
			if code != 0 || diag != "" || strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") ||
				json.Unmarshal([]byte(out), &result) != nil || result.V != 1 || result.Outcome != "ok" ||
				result.Write != "none" || result.Text+"\n" != text {
				t.Fatalf("JSON exit %d, stdout %q, stderr %q", code, out, diag)
			}
		})
	}
}

// TestRedirectedHelp checks that a bare command neither waits for nor consumes stdin.
func TestRedirectedHelp(t *testing.T) {
	binary := buildBinary(t)
	help, diag, code := run(t, binary, "--help")
	if code != 0 || diag != "" || !strings.Contains(help, "unfinished [command]") {
		t.Fatalf("explicit help: exit %d, stdout %q, stderr %q", code, help, diag)
	}

	for _, tc := range []struct {
		name  string
		input string
	}{
		{"idle pipe", ""},
		{"queued input", "reserved for the next command\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader, writer, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := reader.Close(); err != nil {
					t.Error(err)
				}
			})
			t.Cleanup(func() {
				if writer != nil {
					if err := writer.Close(); err != nil {
						t.Error(err)
					}
				}
			})

			if tc.input != "" {
				if _, err := io.WriteString(writer, tc.input); err != nil {
					t.Fatal(err)
				}
			}

			// Keep the writer open so an attempted read cannot succeed on EOF.
			out, diag, code := runWithInput(t, binary, reader)
			if code != 0 || diag != "" || out != help {
				t.Fatalf("bare command: exit %d, stdout %q, stderr %q", code, out, diag)
			}

			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			writer = nil
			remaining, err := io.ReadAll(reader)
			if err != nil || string(remaining) != tc.input {
				t.Fatalf("remaining stdin %q, want %q, error %v", remaining, tc.input, err)
			}
		})
	}
}
