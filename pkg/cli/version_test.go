package cli_test

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/madflojo/unfinished/pkg/cli"
)

func ExampleRunLocal() {
	cli.RunLocal([]string{"version"}, "dev", os.Stdout, os.Stderr)
	// Output: unfinished dev (text, JSON v1)
}

type shortWriter struct{}

func (shortWriter) Write([]byte) (int, error) { return 0, nil }

func TestRunLocal(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
		code int
	}{
		{"version", []string{"version"}, "unfinished v1.2.3 (text, JSON v1)\n", 0},
		{"json", []string{"--json", "version"}, "{\"v\":1,\"outcome\":\"ok\",\"write\":\"none\",\"text\":\"unfinished v1.2.3 (text, JSON v1)\"}\n", 0},
		{"duplicate", []string{"version", "--json", "--json"}, invalid, 2},
		{"unknown", []string{"--bad", "--json"}, invalid, 2},
		{"separator", []string{"version", "--", "--json"}, "", 2},
		{"value", []string{"version", "--name=--json"}, "", 2},
		{"invalid help", []string{"help", "unknown", "--json"}, invalid, 2},
		{"extra with help", []string{"version", "extra", "--help", "--json"}, invalid, 2},
		{"duplicate help", []string{"-h", "--help", "--json"}, invalid, 2},
		{"hidden", []string{"__complete", "version", "--json"}, invalid, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, diag bytes.Buffer
			code := cli.RunLocal(tc.args, "v1.2.3", &out, &diag)
			if code != tc.code || out.String() != tc.want || (diag.Len() > 0) != (tc.want == "") {
				t.Fatalf("exit %d stdout %q stderr %q", code, out.String(), diag.String())
			}
		})
	}
}

const invalid = "{\"v\":1,\"outcome\":\"invalid\",\"write\":\"none\",\"error\":{\"code\":\"invalid_arguments\",\"retry\":\"after_fix\",\"action\":\"help\"}}\n"

func TestShortWrite(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"version", "--json"}, {"bad"}} {
		if got := cli.RunLocal(args, "dev", shortWriter{}, shortWriter{}); got != 1 {
			t.Errorf("%q: exit %d", args, got)
		}
	}
}

func TestHelp(t *testing.T) {
	for _, args := range [][]string{nil, {"help"}, {"--help"}, {"version", "-h"}, {"help", "version"}} {
		var out, diag bytes.Buffer
		if code := cli.RunLocal(args, "dev", &out, &diag); code != 0 || !strings.Contains(out.String(), "version") || diag.Len() != 0 {
			t.Errorf("%q: exit %d stdout %q stderr %q", args, code, out.String(), diag.String())
		}
	}
}
