// Package cli handles Unfinished's command line and process output.
package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

type response struct {
	V       int      `json:"v"`
	Outcome string   `json:"outcome"`
	Write   string   `json:"write"`
	Text    string   `json:"text,omitempty"`
	Error   *problem `json:"error,omitempty"`
}

type problem struct {
	Code   string `json:"code"`
	Retry  string `json:"retry"`
	Action string `json:"action"`
}

// RunLocal handles version and help without opening a registry. Pass arguments
// without the program name. It returns 0 on success, 1 on output failure,
// or 2 for invalid arguments. The caller owns both streams.
func RunLocal(args []string, build string, out, diagnostics io.Writer) int {
	jsonMode, valid := outputMode(args)
	var text string
	if valid {
		text, valid = execute(args, build)
	}
	result := response{V: 1, Outcome: "ok", Write: "none"}
	code := 0
	if !valid {
		code = 2
		result.Outcome = "invalid"
		result.Error = &problem{Code: "invalid_arguments", Retry: "after_fix", Action: "help"}
	} else {
		result.Text = text
	}
	if jsonMode {
		data, err := json.Marshal(result)
		if err != nil {
			return 1
		}
		return emit(out, append(data, '\n'), code)
	}
	if code != 0 {
		return emit(diagnostics, []byte("Invalid arguments. Run unfinished --help.\n"), code)
	}
	return emit(out, []byte(result.Text+"\n"), code)
}

func outputMode(args []string) (jsonMode, valid bool) {
	// Pick the error format even if flag parsing fails before reaching --json.
	jsonFlags, helpFlags := 0, 0
	invalid := false
scan:
	for i, arg := range args {
		switch arg {
		case "--":
			invalid = invalid || i+1 < len(args)
			break scan
		case "--json":
			jsonFlags++
		case "--help", "-h":
			helpFlags++
		case cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd:
			invalid = true
		default:
			if strings.HasPrefix(arg, "--json=") || strings.HasPrefix(arg, "--help=") || strings.HasPrefix(arg, "-h") {
				invalid = true
			}
		}
	}
	return jsonFlags > 0, !invalid && jsonFlags <= 1 && helpFlags <= 1
}

func execute(args []string, build string) (string, bool) {
	var buf bytes.Buffer
	invalid := false
	root := &cobra.Command{Use: "unfinished", SilenceErrors: true, SilenceUsage: true}
	root.CompletionOptions.DisableDefaultCmd = true
	root.PersistentFlags().Bool("json", false, "write a single JSON result")
	root.AddCommand(&cobra.Command{
		Use: "version", Short: "Show the build and supported output formats",
		Args: cobra.NoArgs,
		Run:  func(_ *cobra.Command, _ []string) { buf.WriteString("unfinished " + build + " (text, JSON v1)") },
	})
	// Cobra normally handles --help before validating positional arguments.
	defaultHelp := root.HelpFunc()
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		if cmd.Flags().NArg() != 0 {
			invalid = true
			return
		}
		defaultHelp(cmd, args)
	})
	root.SetHelpCommand(&cobra.Command{
		Use:       "help [version]",
		Short:     "Show command help",
		Args:      cobra.MatchAll(cobra.MaximumNArgs(1), cobra.OnlyValidArgs),
		ValidArgs: []string{"version"},
		RunE: func(_ *cobra.Command, args []string) error {
			target, _, err := root.Find(args)
			if err != nil {
				return err
			}
			target.InitDefaultHelpFlag()
			return target.Help()
		},
	})
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs(append([]string{}, args...))
	if err := root.Execute(); err != nil || invalid {
		return "", false
	}
	return strings.TrimSuffix(buf.String(), "\n"), true
}

func emit(w io.Writer, data []byte, code int) int {
	n, err := w.Write(data)
	if err != nil || n != len(data) {
		return 1
	}
	return code
}
