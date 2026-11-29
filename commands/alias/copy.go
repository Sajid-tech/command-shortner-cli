package alias

import (
	"fmt"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/engine"
	"github.com/Sajid-tech/command-shortner-cli/placeholder"
	"github.com/Sajid-tech/command-shortner-cli/platform"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewCopyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                "copy <alias> [name=value...] [args...]",
		Aliases:            []string{"cp"},
		Short:              "Copy an alias's command to the clipboard instead of running it",
		Args:               cobra.MinimumNArgs(1),
		DisableFlagParsing: true,
		ValidArgsFunction:  shared.CompleteAliases,
		RunE: func(cmd *cobra.Command, args []string) error {
			if args[0] == "-h" || args[0] == "--help" {
				return cmd.Help()
			}
			r := app.Get().Runner()
			t, err := r.Resolve(args[0])
			if err != nil {
				return shared.NotFound(args[0])
			}
			if t.Kind == engine.KindAlias && t.Alias.IsWorkflow() {
				return fmt.Errorf("%s is a workflow; copy its steps one by one", t.Name)
			}
			template := t.Template(false)
			values, extra := engine.SplitValues(args[1:], r.VarNames(t))
			values, err = r.FillValues(app.Get().Ctx, template, values, "")
			if err != nil {
				return shared.DescribeRunError(err)
			}
			text := placeholder.Render(template, values, nil)
			if len(extra) > 0 {
				text += " " + r.Shell.Join(extra)
			}
			if err := platform.CopyToClipboard(text); err != nil {
				fmt.Fprintln(ui.Out, text)
				return err
			}
			ui.Success("Copied: %s", text)
			return nil
		},
	}
	return cmd
}
