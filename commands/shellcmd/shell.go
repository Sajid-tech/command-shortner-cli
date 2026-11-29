package shellcmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/suggest/hooks"
	"github.com/spf13/cobra"
)

func detectShellName() string {
	if os.Getenv("PSModulePath") != "" && os.Getenv("SHELL") == "" {
		return "powershell"
	}
	return filepath.Base(os.Getenv("SHELL"))
}

func NewShellCmd() *cobra.Command {
	return &cobra.Command{
		Use:       "shell [bash|zsh|fish|powershell]",
		Short:     "Print shell setup: tab completion + smart alias suggestions",
		ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
		Args:      cobra.MaximumNArgs(1),
		Long: `Add one line to your shell config to get tab completion and smart suggestions:

  bash  (~/.bashrc):        eval "$(boost shell bash)"
  zsh   (~/.zshrc):         eval "$(boost shell zsh)"
  fish  (config.fish):      boost shell fish | source
  PowerShell ($PROFILE):    boost shell powershell | Out-String | Invoke-Expression`,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := ""
			if len(args) == 1 {
				name = args[0]
			} else {
				name = detectShellName()
			}
			if name == "pwsh" {
				name = "powershell"
			}
			hook, err := hooks.Script(name, storage.CommandLog())
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintln(out, hook)
			switch name {
			case "bash":
				return cmd.Root().GenBashCompletionV2(out, true)
			case "zsh":
				return cmd.Root().GenZshCompletion(out)
			case "fish":
				return cmd.Root().GenFishCompletion(out, true)
			case "powershell":
				return cmd.Root().GenPowerShellCompletionWithDesc(out)
			}
			return nil
		},
	}
}
