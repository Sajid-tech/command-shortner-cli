package run

import (
	"fmt"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/engine"
	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewAgainCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "again",
		Aliases: []string{"!!"},
		Short:   "Run the last boost command again",
		RunE: func(cmd *cobra.Command, args []string) error {
			last, ok := storage.LastRun()
			if !ok {
				return fmt.Errorf("nothing has been run with boost yet")
			}
			r := app.Get().Runner()
			var t engine.Target
			if last.Kind == string(engine.KindShell) {
				t = engine.Target{Kind: engine.KindShell, Name: last.Name, Shell: last.Name}
			} else {
				var err error
				t, err = r.Resolve(last.Name)
				if err != nil {
					return fmt.Errorf("%q no longer exists", last.Name)
				}
			}
			label := last.Name
			if len(last.Args) > 0 {
				label += " " + strings.Join(last.Args, " ")
			}
			fmt.Fprintln(ui.ErrOut, ui.Magenta.Render("↻ again: ")+label)
			return shared.RunTarget(t, engine.Flags{Env: last.Env, Hosts: last.Hosts}, last.Values, last.Args)
		},
	}
}
