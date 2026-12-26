package cli

import (
	"strings"

	"github.com/spf13/cobra"
)

// completionCommand generates shell adapters. The adapters query the local
// command tree for suggestions without loading settings or work items.
func completionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "completion SHELL",
		Short: "Generate a shell completion script",
		Long:  "Generate a script for Bash, Zsh, Fish or PowerShell. Enable shell completion first. Use --json to wrap the script in the text field.",
		Example: `  source <(unfinished completion bash)
  source <(unfinished completion zsh)
  unfinished completion fish | source
  unfinished completion powershell | Out-String | Invoke-Expression`,
		ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
		Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, out := cmd.Root(), cmd.OutOrStdout()

			switch args[0] {
			case "bash":
				return root.GenBashCompletionV2(out, false)
			case "zsh":
				return root.GenZshCompletionNoDesc(out)
			case "fish":
				return root.GenFishCompletion(out, false)
			default:
				return root.GenPowerShellCompletion(out)
			}
		},
	}
}

// localCompletion handles malformed prefixes before Cobra can echo them to
// stderr. An empty result delegates suggestions to Cobra. Directive 4 disables
// file suggestions.
func localCompletion(root *cobra.Command, words []string) string {
	current := words[len(words)-1]
	if strings.Contains(current, "=") {
		return ":4"
	}

	var positional []string
	jsonSeen, helpSeen := false, false

	for _, word := range words[:len(words)-1] {
		switch {
		case word == "--json" && !jsonSeen:
			jsonSeen = true
		case (word == "--help" || word == "-h") && !helpSeen:
			helpSeen = true
		case strings.HasPrefix(word, "-"), word == "":
			return ":4"
		default:
			positional = append(positional, word)
		}
	}

	cmd, args, err := root.Find(positional)
	if err != nil || (len(args) > 0 && cmd.ValidateArgs(args) != nil) {
		return ":4"
	}

	// Cobra stops completing after help, but help also supports JSON.
	if helpSeen && !jsonSeen && strings.HasPrefix(current, "-") && strings.HasPrefix("--json", current) {
		return "--json\n:4"
	}

	return ""
}
