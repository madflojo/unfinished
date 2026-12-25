// Package cli handles Unfinished's command line and process output.
package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

// response is the single JSON object returned by a local command.
type response struct {
	// V identifies the output schema independently of the executable version.
	V int `json:"v"`
	// Outcome is "ok" on success and "invalid" for a rejected invocation.
	Outcome string `json:"outcome"`
	// Write is always "none" because local commands never change the registry.
	Write string `json:"write"`
	// Text contains successful output without the final line break.
	Text string `json:"text,omitempty"`
	// Error is present only when argument validation fails.
	Error *problem `json:"error,omitempty"`
}

// problem describes how to correct an invocation without exposing caller input.
type problem struct {
	// Code identifies the failure independently of human-readable messages.
	Code string `json:"code"`
	// Retry tells callers whether to change the request before retrying.
	Retry string `json:"retry"`
	// Action names a command the caller can use for recovery.
	Action string `json:"action"`
	// Field names a known invalid option without its leading dashes.
	Field string `json:"field,omitempty"`
	// Suggestion gives a safe correction when the cause is known.
	Suggestion string `json:"suggestion,omitempty"`
}

// invalidArguments returns a fresh diagnostic with optional field guidance.
func invalidArguments(field, suggestion string) *problem {
	return &problem{
		Code:       "invalid_arguments",
		Retry:      "after_fix",
		Action:     "help",
		Field:      field,
		Suggestion: suggestion,
	}
}

// RunLocal handles version, completion and help without opening a registry. Pass arguments
// without the program name. It returns 0 on success, 1 on output failure,
// or 2 for invalid arguments. The caller owns both streams.
func RunLocal(args []string, build string, out, diagnostics io.Writer) int {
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

// outputMode scans through the first separator so a later --json still selects
// the error format. Catch duplicates and special tokens Cobra may consume
// silently. Leave command names, other flags and argument counts to Cobra.
func outputMode(args []string) (bool, *problem) {
	jsonFlags, helpFlags := 0, 0
	// Assigned values select the error format but do not count as bare flags.
	jsonRequested := false
	var issue *problem

scan:
	for i, arg := range args {
		switch arg {
		case "--":
			if i+1 < len(args) {
				issue = invalidArguments("", "")
			}
			break scan
		case "--json":
			jsonRequested = true
			jsonFlags++
		case "--help", "-h":
			helpFlags++
		case cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd:
			issue = invalidArguments("", "")
		default:
			switch {
			case strings.HasPrefix(arg, "--json="):
				jsonRequested = true
				issue = invalidArguments("json", "Use --json without a value.")
			case strings.HasPrefix(arg, "--help="), strings.HasPrefix(arg, "-h="):
				issue = invalidArguments("help", "Use --help without a value.")
			case strings.HasPrefix(arg, "-h"), strings.HasPrefix(arg, "-test."):
				issue = invalidArguments("", "")
			}
		}
	}

	switch {
	case jsonFlags > 1:
		return jsonRequested, invalidArguments("json", "Use --json only once.")
	case helpFlags > 1:
		return jsonRequested, invalidArguments("help", "Use --help or -h only once.")
	default:
		return jsonRequested, issue
	}
}

// execute captures output from a fresh command tree. Discard parser diagnostics
// on failure because they can contain sensitive arguments.
func execute(args []string, build string) (string, bool) {
	var buf bytes.Buffer
	invalid := false

	const description = "Show the build and supported output formats. Text is the default.\nNo network access or registry is required."
	const examples = "  unfinished version\n  unfinished version --json"

	root := &cobra.Command{
		Use:           "unfinished",
		Long:          description,
		Example:       examples,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.CompletionOptions.SetDefaultShellCompDirective(cobra.ShellCompDirectiveNoFileComp)
	root.AddCommand(completionCommand())
	root.PersistentFlags().Bool("json", false, "write a single JSON result")

	root.AddCommand(&cobra.Command{
		Use:     "version",
		Long:    description,
		Example: examples,
		Short:   "Show the build and supported output formats",
		Args:    cobra.NoArgs,
		Run:     func(_ *cobra.Command, _ []string) { buf.WriteString("unfinished " + build + " (text, JSON v1)") },
	})

	// Cobra normally handles --help before validating positional arguments.
	defaultHelp := root.HelpFunc()
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		if targets := cmd.Flags().Args(); len(targets) != 0 {
			if cmd == root || cmd.ValidateArgs(targets) != nil {
				invalid = true
				return
			}

			if cmd.Name() == "help" {
				// Route "help version -h" to the target's help.
				invalid = cmd.RunE(cmd, targets) != nil
				return
			}
		}

		defaultHelp(cmd, args)
	})

	root.SetHelpCommand(&cobra.Command{
		Use:       "help [command]",
		Short:     "Show command help",
		Args:      cobra.MatchAll(cobra.MaximumNArgs(1), cobra.OnlyValidArgs),
		ValidArgs: []string{"version", "completion"},
		RunE: func(_ *cobra.Command, args []string) error {
			target, _, err := root.Find(args)
			if err != nil {
				return err
			}

			target.InitDefaultHelpFlag()
			return target.Help()
		},
	})

	if len(args) > 1 && args[0] == cobra.ShellCompNoDescRequestCmd {
		root.InitDefaultHelpCmd()
		if !validPrefix(root, args[1:]) {
			// Suppress filename fallback on malformed input.
			return ":4", true
		}
	}

	root.SetOut(&buf)
	// Cobra writes completion protocol diagnostics to stderr.
	root.SetErr(io.Discard)
	root.SetArgs(append([]string{}, args...))

	if err := root.Execute(); err != nil || invalid {
		return "", false
	}

	return strings.TrimSuffix(buf.String(), "\n"), true
}

// emit writes once. A failed or short write takes precedence over the command
// status because the caller may have received an incomplete result.
func emit(w io.Writer, data []byte, code int) int {
	n, err := w.Write(data)
	if err != nil || n != len(data) {
		return 1
	}

	return code
}
