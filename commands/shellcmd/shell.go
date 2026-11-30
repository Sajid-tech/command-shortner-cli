package shellcmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/shellsetup"
	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/suggest/hooks"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

func detectShellName() string {
	if os.Getenv("PSModulePath") != "" && os.Getenv("SHELL") == "" {
		return "powershell"
	}
	return filepath.Base(os.Getenv("SHELL"))
}

func NewShellCmd() *cobra.Command {
	var install, uninstall bool
	cmd := &cobra.Command{
		Use:       "shell [bash|zsh|fish|powershell]",
		Short:     "Shell setup: type aliases directly, tab completion, smart suggestions",
		ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
		Args:      cobra.MaximumNArgs(1),
		Long: `boost sets up your shell automatically when you install or update it, so you can
type aliases directly (deploy instead of boost deploy) and get tab completion and
smart suggestions. It adds one line to your shell config file.

  boost shell --uninstall   remove that line (boost won't add it again)
  boost shell --install     add it again

To set it up by hand instead, add this line to your shell config:

  bash  (~/.bashrc):        eval "$(boost shell bash)"
  zsh   (~/.zshrc):         eval "$(boost shell zsh)"
  fish  (config.fish):      boost shell fish | source
  PowerShell ($PROFILE):    boost shell powershell | Out-String | Invoke-Expression

Real commands always win: if an alias is named like a command on your computer,
typing the name runs the command, and the alias still works as boost <name>.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			switch {
			case install && uninstall:
				return fmt.Errorf("use either --install or --uninstall")
			case install:
				return turnOn()
			case uninstall:
				return turnOff()
			}
			return printScript(cmd, args)
		},
	}
	cmd.Flags().BoolVar(&install, "install", false, "add the setup line to your shell config")
	cmd.Flags().BoolVar(&uninstall, "uninstall", false, "remove the setup line from your shell config")
	return cmd
}

func turnOn() error {
	st := app.Get().State()
	res := shellsetup.TurnOn(st)
	switch res.Status {
	case shellsetup.StatusAdded:
		ui.Success("Added boost to %s. Open a new terminal, then type your aliases directly.", setupFiles(res))
	case shellsetup.StatusAlreadySet:
		ui.Success("Already set up in %s", setupFiles(res))
	case shellsetup.StatusSkipped:
		return fmt.Errorf("shell setup is turned off by BOOST_NO_SHELL_SETUP or CI")
	case shellsetup.StatusUnsupported:
		return fmt.Errorf("could not find your shell's config file; add the line by hand (see boost shell --help)")
	default:
		return res.Err
	}
	if res.Blocked() {
		ui.Warn("PowerShell blocks profile scripts on this computer, so aliases can't be typed directly there yet.")
		ui.Hint("Allow them once with: " + ui.ExecutionPolicyFix)
	}
	return nil
}

func GuardZshCompdef(script, name string) string {
	plain := "compdef _" + name + " " + name
	guarded := "if (( ! ${+functions[compdef]} )); then autoload -Uz compinit && compinit -i 2>/dev/null; fi\n" +
		"(( ${+functions[compdef]} )) && " + plain
	return strings.Replace(script, "\n"+plain+"\n", "\n"+guarded+"\n", 1)
}

func setupFiles(res shellsetup.Result) string {
	if len(res.Targets) == 0 {
		return res.Target.File
	}
	files := make([]string, 0, len(res.Targets))
	for _, t := range res.Targets {
		files = append(files, t.File)
	}
	return strings.Join(files, ", ")
}

func turnOff() error {
	file, removed, err := shellsetup.TurnOff(app.Get().State())
	if err != nil {
		return err
	}
	if removed {
		ui.Success("Removed the boost line from %s. Open a new terminal for it to take effect.", file)
	} else {
		ui.Info("No boost line found. Automatic setup is now off.")
	}
	ui.Hint("Turn it back on any time with: boost shell --install")
	return nil
}

func printScript(cmd *cobra.Command, args []string) error {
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
		var b strings.Builder
		if err := cmd.Root().GenZshCompletion(&b); err != nil {
			return err
		}
		_, err := io.WriteString(out, GuardZshCompdef(b.String(), cmd.Root().Name()))
		return err
	case "fish":
		return cmd.Root().GenFishCompletion(out, true)
	case "powershell":
		return cmd.Root().GenPowerShellCompletionWithDesc(out)
	}
	return nil
}
