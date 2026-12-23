// Package acceptance_test exercises the built command through process streams.
package acceptance_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "unfinished-build-*")
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			panic(err)
		}
	}()
	binary = filepath.Join(dir, "unfinished")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir = "../.."
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		panic(err)
	}
	m.Run()
}

func isolatedEnv(dir string) []string {
	return []string{
		"HOME=" + dir, "USERPROFILE=" + dir,
		"XDG_CONFIG_HOME=" + dir, "XDG_DATA_HOME=" + dir,
		"UNFINISHED_REGISTRY=" + filepath.Join(dir, "registry.db"),
	}
}

func run(t testing.TB, args ...string) (string, string, int) {
	t.Helper()
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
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

func TestVersion(t *testing.T) {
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
		{"unexpected argument", []string{"version", "extra"}, "", "Invalid arguments. Run unfinished --help.\n", 2},
		{"unexpected flag", []string{"version", "--bad", "--json"}, invalid, "", 2},
		{"unexpected command", []string{"invalid", "--json"}, invalid, "", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stdout, stderr, code := run(t, tc.args...)
			if stdout != tc.stdout || stderr != tc.stderr || code != tc.code {
				t.Fatalf("exit %d stdout %q stderr %q", code, stdout, stderr)
			}
		})
	}
}

func TestBrokenPipe(t *testing.T) {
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
