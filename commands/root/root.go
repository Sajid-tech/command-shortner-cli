package root

import (
	"errors"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/ai"
	"github.com/Sajid-tech/command-shortner-cli/commands/alias"
	"github.com/Sajid-tech/command-shortner-cli/commands/insights"
	"github.com/Sajid-tech/command-shortner-cli/commands/project"
	"github.com/Sajid-tech/command-shortner-cli/commands/run"
	"github.com/Sajid-tech/command-shortner-cli/commands/secret"
	"github.com/Sajid-tech/command-shortner-cli/commands/share"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/commands/shellcmd"
	"github.com/Sajid-tech/command-shortner-cli/commands/stack"
	"github.com/Sajid-tech/command-shortner-cli/platform"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

var builtins = []string{"help", "completion", "__complete", "__completeNoDesc"}

func New(version string) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "boost",
		Short:         "Save long terminal commands as short aliases, and run them anywhere",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.ArbitraryArgs,
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) > 0 {
				return nil, cobra.ShellCompDirectiveDefault
			}
			return shared.CompleteTargets(toComplete), cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return shared.RunByName(args[0], args[1:], false)
			}
			return home(cmd)
		},
	}
	cmd.SetVersionTemplate("boost {{.Version}}\n")
	cmd.SetOut(ui.Out)
	cmd.SetErr(ui.ErrOut)
	cmd.AddCommand(alias.Commands()...)
	cmd.AddCommand(run.Commands()...)
	cmd.AddCommand(project.Commands()...)
	cmd.AddCommand(stack.Commands()...)
	cmd.AddCommand(insights.Commands()...)
	cmd.AddCommand(share.Commands()...)
	cmd.AddCommand(shellcmd.Commands()...)
	cmd.AddCommand(secret.Commands()...)
	cmd.AddCommand(ai.Commands()...)
	cmd.AddCommand(NewFixWindowsCmd())
	cmd.AddCommand(NewWelcomeCmd(version))
	return cmd
}

func connect(root *cobra.Command) {
	shared.IsSubcommand = func(name string) bool { return IsSubcommand(root, name) }
	shared.SubcommandNames = func() []string {
		var out []string
		for _, c := range root.Commands() {
			if !c.Hidden {
				out = append(out, c.Name())
			}
		}
		return out
	}
}

func IsSubcommand(root *cobra.Command, name string) bool {
	for _, b := range builtins {
		if b == name {
			return true
		}
	}
	for _, c := range root.Commands() {
		if c.Name() == name {
			return true
		}
		for _, a := range c.Aliases {
			if a == name {
				return true
			}
		}
	}
	return false
}

func Execute(version string) int {
	_, restoreOut := platform.PrepareConsole(os.Stdout)
	defer restoreOut()
	_, restoreErr := platform.PrepareConsole(os.Stderr)
	defer restoreErr()
	return ExecuteArgs(version, os.Args[1:])
}

func ExecuteArgs(version string, args []string) int {
	app.Get().Version = version
	root := New(version)
	connect(root)
	maybeFirstRunWelcome(version, args)
	name, err := dispatch(root, args)
	afterCommand(name)
	return exitCode(err)
}

func dispatch(root *cobra.Command, args []string) (string, error) {
	if IsShortcut(root, args) {
		return "shortcut", shared.RunByName(args[0], args[1:], false)
	}
	root.SetArgs(args)
	executed, err := root.ExecuteC()
	if executed != nil {
		return executed.Name(), err
	}
	return "", err
}

func IsShortcut(root *cobra.Command, args []string) bool {
	return len(args) > 0 && !strings.HasPrefix(args[0], "-") && !IsSubcommand(root, args[0])
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var ee shared.ExitError
	if errors.As(err, &ee) {
		return ee.Code
	}
	ui.Error("%s", err)
	return 1
}
