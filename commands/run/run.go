package run

import (
	"fmt"

	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

const runHelp = `Run an alias or project task.

Anything after the alias is added to the end of the command, and name=value
fills a {{placeholder}}. Everything after -- is passed through untouched.

Options:
  -s, --silent     don't print the command before running
  -n, --dry-run    show what would run, without running it
  -y, --yes        skip confirmation questions
  -e, --env NAME   use an environment profile (e.g. staging, prod)
      --log        save the output (see it later with boost logs)
      --resume     continue a failed workflow from where it stopped
  @host            run on a server over SSH (@all for every host)

Examples:
  boost run gs
  boost run gc message="fix login bug"
  boost run gl -5
  boost run deploy --env staging
  boost run disk @prod-server`

func NewRunCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                "run <alias> [name=value...] [args...]",
		Short:              "Run an alias or task (same as boost <alias>)",
		Long:               runHelp,
		DisableFlagParsing: true,
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) > 0 {
				return nil, cobra.ShellCompDirectiveDefault
			}
			return shared.CompleteTargets(toComplete), cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return shared.PickAndRun("")
			}
			if args[0] == "-h" || args[0] == "--help" {
				fmt.Fprintln(ui.Out, runHelp)
				return nil
			}
			return shared.RunByName(args[0], args[1:], true)
		},
	}
	return cmd
}
