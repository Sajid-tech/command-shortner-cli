package root

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

func home(cmd *cobra.Command) error {
	a := app.Get()
	hasItems := len(a.WS().Entries()) > 0 || len(a.Runner().Tasks()) > 0
	if ui.IsInteractive() && hasItems {
		fmt.Fprintln(ui.Out, ui.Accent.Render("⚡ boost "+a.Version)+ui.Dim.Render("  ·  "+shared.TimeSavedLine()))
		return shared.PickAndRun("")
	}
	fmt.Fprintln(ui.Out, Welcome())
	fmt.Fprintln(ui.Out)
	return cmd.Help()
}

func Welcome() string {
	lines := []string{
		"Save long commands as short aliases.",
		"",
		ui.Bold.Render("Quick start"),
		"  " + ui.Yellow.Render(`boost add gs "git status"`) + "   save a command",
		"  " + ui.Yellow.Render("boost gs") + "                     run it",
		"  " + ui.Yellow.Render("boost") + "                        search and run anything",
		"  " + ui.Yellow.Render("boost tasks") + "                  see this project's tasks",
	}
	if top := shared.TopAliases(3); len(top) > 0 {
		lines = append(lines, "", ui.Bold.Render("Your most used"))
		for _, t := range top {
			lines = append(lines, "  "+ui.Green.Render(t))
		}
	}
	return ui.Box("⚡ boost "+app.Get().Version, lines...)
}
