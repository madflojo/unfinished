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

// validPrefix checks complete words before Cobra can echo malformed arguments
// to process stderr. Only --json can precede another word in a local request.
func validPrefix(root *cobra.Command, words []string) bool {
	if strings.Contains(words[len(words)-1], "=") {
		return false
	}

	var positional []string
	jsonSeen := false

	for _, word := range words[:len(words)-1] {
		switch {
		case word == "--json" && !jsonSeen:
			jsonSeen = true
		case strings.HasPrefix(word, "-"), word == "":
			return false
		default:
			positional = append(positional, word)
		}
	}

	cmd, args, err := root.Find(positional)
	return err == nil && (len(args) == 0 || cmd.ValidateArgs(args) == nil)
}
