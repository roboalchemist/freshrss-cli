package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Generate shell completion scripts",
	Long: `Generate shell completion scripts for freshrss.

To load completions:

Bash:
  $ source <(freshrss completion bash)

  # To load completions for each session, execute once:
  # Linux:
  $ freshrss completion bash > /etc/bash_completion.d/freshrss
  # macOS:
  $ freshrss completion bash > $(brew --prefix)/etc/bash_completion.d/freshrss

Zsh:
  $ source <(freshrss completion zsh)

  # To load completions for each session, execute once:
  $ freshrss completion zsh > "${fpath[1]}/_freshrss"

Fish:
  $ freshrss completion fish | source

  # To load completions for each session, execute once:
  $ freshrss completion fish > ~/.config/fish/completions/freshrss.fish

PowerShell:
  PS> freshrss completion powershell | Out-String | Invoke-Expression
`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	RunE: func(cmd *cobra.Command, args []string) error {
		switch args[0] {
		case "bash":
			return cmd.Root().GenBashCompletionV2(os.Stdout, true)
		case "zsh":
			return cmd.Root().GenZshCompletion(os.Stdout)
		case "fish":
			return cmd.Root().GenFishCompletion(os.Stdout, true)
		case "powershell":
			return cmd.Root().GenPowerShellCompletionWithDesc(os.Stdout)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(completionCmd)
}
