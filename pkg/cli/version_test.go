package cli_test

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/madflojo/unfinished/pkg/cli"
)

func ExampleCLI_Run() {
	cmd := cli.New(cli.Config{Version: "dev", Stdout: os.Stdout, Stderr: os.Stderr})

	cmd.Run([]string{"version"})
	// Output: unfinished dev (text, JSON v1)
}

// shortWriter simulates a writer that silently discards its input.
type shortWriter struct{}

// Write reports no progress and no explicit error.
func (shortWriter) Write([]byte) (int, error) { return 0, nil }

// Expected JSON includes the final newline written to stdout.
const (
	jsonValue     = `{"v":1,"outcome":"invalid","write":"none","error":{"code":"invalid_arguments","retry":"after_fix","action":"help","field":"json","suggestion":"Use --json without a value."}}` + "\n"
	invalid       = `{"v":1,"outcome":"invalid","write":"none","error":{"code":"invalid_arguments","retry":"after_fix","action":"help"}}` + "\n"
	duplicateJSON = `{"v":1,"outcome":"invalid","write":"none","error":{"code":"invalid_arguments","retry":"after_fix","action":"help","field":"json","suggestion":"Use --json only once."}}` + "\n"
	duplicateHelp = `{"v":1,"outcome":"invalid","write":"none","error":{"code":"invalid_arguments","retry":"after_fix","action":"help","field":"help","suggestion":"Use --help or -h only once."}}` + "\n"
)

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
		code int
	}{
		{"version", []string{"version"}, "unfinished v1.2.3 (text, JSON v1)\n", 0},
		{"json", []string{"--json", "version"}, "{\"v\":1,\"outcome\":\"ok\",\"write\":\"none\",\"text\":\"unfinished v1.2.3 (text, JSON v1)\"}\n", 0},
		{"help value", []string{"version", "--help=secret", "--json"}, `{"v":1,"outcome":"invalid","write":"none","error":{"code":"invalid_arguments","retry":"after_fix","action":"help","field":"help","suggestion":"Use --help without a value."}}` + "\n", 2},
		{"json value", []string{"--json", "version", "--json=secret"}, jsonValue, 2},
		{"json false", []string{"version", "--json=false"}, jsonValue, 2},
		{"empty json value", []string{"--json=", "version"}, jsonValue, 2},
		{"value with duplicate help", []string{"-h", "--help", "--json=secret"}, duplicateHelp, 2},
		{"value after separator", []string{"version", "--", "--json=secret"}, "", 2},
		{"unknown help target", []string{"help", "secret", "-h", "--json"}, invalid, 2},
		{"extra help target", []string{"help", "version", "extra", "-h", "--json"}, invalid, 2},
		{"duplicate", []string{"version", "--json", "--json"}, duplicateJSON, 2},
		{"unknown", []string{"--bad", "--json"}, invalid, 2},
		{"separator", []string{"version", "--", "--json"}, "", 2},
		{"value", []string{"version", "--name=--json"}, "", 2},
		{"invalid help", []string{"help", "unknown", "--json"}, invalid, 2},
		{"extra with help", []string{"version", "extra", "--help", "--json"}, invalid, 2},
		{"duplicate help", []string{"-h", "--help", "--json"}, duplicateHelp, 2},
		{"hidden", []string{"__complete", "version", "--json"}, invalid, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, diag bytes.Buffer
			cmd := cli.New(cli.Config{Version: "v1.2.3", Stdout: &out, Stderr: &diag})

			code := cmd.Run(tc.args)
			if code != tc.code || out.String() != tc.want || (diag.Len() > 0) != (tc.want == "") {
				t.Fatalf("exit %d stdout %q stderr %q", code, out.String(), diag.String())
			}
		})
	}
}

func TestShortWrite(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"version", "--json"}, {"bad"}} {
		cmd := cli.New(cli.Config{Version: "dev", Stdout: shortWriter{}, Stderr: shortWriter{}})

		if got := cmd.Run(args); got != 1 {
			t.Errorf("%q: exit %d", args, got)
		}
	}
}

func TestHelp(t *testing.T) {
	for _, args := range [][]string{nil, {"help"}, {"--help"}, {"version", "-h"}, {"help", "version"}} {
		var out, diag bytes.Buffer
		cmd := cli.New(cli.Config{Version: "dev", Stdout: &out, Stderr: &diag})

		if code := cmd.Run(args); code != 0 || !strings.Contains(out.String(), "version") || diag.Len() != 0 {
			t.Errorf("%q: exit %d stdout %q stderr %q", args, code, out.String(), diag.String())
		}
	}
}

// TestDuplicateHelp ensures a known correction never reflects other input.
func TestDuplicateHelp(t *testing.T) {
	var out, diag bytes.Buffer
	cmd := cli.New(cli.Config{Version: "dev", Stdout: &out, Stderr: &diag})

	code := cmd.Run([]string{"-h", "--help", "secret"})
	if code != 2 || out.Len() != 0 || diag.String() != "Use --help or -h only once.\n" {
		t.Fatalf("exit %d stdout %q stderr %q", code, out.String(), diag.String())
	}
}

func TestReuseCLI(t *testing.T) {
	var out, diag bytes.Buffer
	cmd := cli.New(cli.Config{Version: "dev", Stdout: &out, Stderr: &diag})

	if code := cmd.Run([]string{"bad", "--json"}); code != 2 {
		t.Fatalf("invalid command exit %d", code)
	}
	out.Reset()

	if code := cmd.Run([]string{"version"}); code != 0 || out.String() != "unfinished dev (text, JSON v1)\n" || diag.Len() != 0 {
		t.Fatalf("exit %d stdout %q stderr %q", code, out.String(), diag.String())
	}
}

func TestMissingWriter(t *testing.T) {
	for _, tc := range []struct {
		command string
		config  cli.Config
		want    int
	}{
		{"version", cli.Config{}, 1},
		{"bad", cli.Config{}, 1},
		{"version", cli.Config{Stdout: io.Discard}, 0},
		{"bad", cli.Config{Stderr: io.Discard}, 2},
	} {
		cmd := cli.New(tc.config)

		if code := cmd.Run([]string{tc.command}); code != tc.want {
			t.Errorf("%q: exit %d, want %d", tc.command, code, tc.want)
		}
	}
}

func ExampleRunLocal() {
	cli.RunLocal([]string{"version"}, "dev", os.Stdout, os.Stderr)
	// Output: unfinished dev (text, JSON v1)
}
