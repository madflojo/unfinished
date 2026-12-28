// Package cli handles Unfinished's command line and process output.
package cli

import (
	"encoding/json"
	"io"

	"github.com/spf13/cobra"
)

// Config supplies the build version and caller-owned output streams.
type Config struct {
	Version string
	Stdout  io.Writer
	Stderr  io.Writer
}

// CLI runs commands with a fresh set of flags on each call.
type CLI struct {
	config Config
}

// New copies config without opening the registry or contacting GitHub.
func New(config Config) *CLI {
	return &CLI{config: config}
}

// RunLocal preserves the original single-call API for local commands.
func RunLocal(args []string, build string, out, diagnostics io.Writer) int {
	return New(Config{Version: build, Stdout: out, Stderr: diagnostics}).Run(args)
}

// Run takes arguments without the executable name and leaves both streams open.
// It returns 0 on success, 1 if output fails (including a missing destination),
// or 2 for invalid arguments. Concurrent calls require concurrency-safe writers.
func (c *CLI) Run(args []string) int {
	build, out, diagnostics := c.config.Version, c.config.Stdout, c.config.Stderr

	// The shell passes the unfinished command line as data. Even --json
	// belongs to that line and must not change the completion protocol.
	if len(args) > 1 && args[0] == cobra.ShellCompNoDescRequestCmd {
		text, ok := execute(args, build)
		if !ok {
			return 2
		}

		return emit(out, []byte(text+"\n"), 0)
	}

	jsonMode, issue := outputMode(args)
	result := response{V: 1, Outcome: "ok", Write: "none"}
	if issue == nil {
		text, valid := execute(args, build)
		if valid {
			result.Text = text
		} else {
			issue = invalidArguments("", "")
		}
	}

	code := 0
	if issue != nil {
		code = 2
		result.Outcome = "invalid"
		result.Error = issue
	}

	if jsonMode {
		data, err := json.Marshal(result)
		if err != nil {
			return 1
		}

		return emit(out, append(data, '\n'), code)
	}

	if issue != nil {
		message := issue.Suggestion
		if message == "" {
			message = "Invalid arguments. Run unfinished --help."
		}

		return emit(diagnostics, []byte(message+"\n"), code)
	}

	return emit(out, []byte(result.Text+"\n"), code)
}
