package run

import (
	"fmt"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/alias"
	"github.com/Sajid-tech/command-shortner-cli/commands/insights"
	"github.com/Sajid-tech/command-shortner-cli/commands/project"
	"github.com/Sajid-tech/command-shortner-cli/commands/share"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/commands/shellcmd"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewInteractiveCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "interactive",
		Aliases: []string{"i", "menu"},
		Short:   "Open a menu to manage and run your aliases",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !ui.IsInteractive() {
				return fmt.Errorf("interactive mode needs a terminal")
			}
			fmt.Fprintln(ui.Out, ui.Accent.Render("⚡ boost interactive mode"))
			for {
				choice, err := ui.Select("What would you like to do?", []ui.Option{
					{Label: "▶  Run something", Value: "run"},
					{Label: "＋ Add an alias", Value: "add"},
					{Label: "✎  Edit an alias", Value: "edit"},
					{Label: "✖  Remove an alias", Value: "remove"},
					{Label: "⧉  Copy a command", Value: "copy"},
					{Label: "☰  List aliases", Value: "list"},
					{Label: "⚙  Project tasks", Value: "tasks"},
					{Label: "📊 Stats", Value: "stats"},
					{Label: "💡 Suggestions from my history", Value: "suggest"},
					{Label: "⇪  Export aliases", Value: "export"},
					{Label: "Exit", Value: "exit"},
				}, false)
				if err != nil || choice == "exit" {
					fmt.Fprintln(ui.Out, ui.Cyan.Render("Bye! 👋"))
					return nil
				}
				var actionErr error
				switch choice {
				case "run":
					actionErr = shared.PickAndRun("")
				case "add":
					actionErr = interactiveAdd()
				case "list":
					actionErr = runSub("list")
				case "tasks":
					actionErr = runSub("tasks")
				case "stats":
					actionErr = runSub("stats")
				case "suggest":
					actionErr = runSub("suggest")
				case "export":
					actionErr = runSub("export")
				case "edit", "remove", "copy":
					names := app.Get().WS().Names()
					if len(names) == 0 {
						ui.Warn("No aliases yet")
						continue
					}
					opts := make([]ui.Option, len(names))
					for i, n := range names {
						opts[i] = ui.Option{Label: n, Value: n}
					}
					name, err := ui.Select("Which alias?", opts, true)
					if err != nil {
						continue
					}
					actionErr = runSub(choice, name)
				}
				app.Get().Reload()
				if actionErr != nil {
					if _, ok := actionErr.(shared.ExitError); !ok {
						ui.Error("%v", actionErr)
					}
				}
				fmt.Fprintln(ui.Out)
			}
		},
	}
}

func interactiveAdd() error {
	name, err := ui.Input("Alias name", "e.g. gs", "")
	if err != nil || strings.TrimSpace(name) == "" {
		return nil
	}
	command, err := ui.Input("Command", "e.g. git status", "")
	if err != nil || strings.TrimSpace(command) == "" {
		return nil
	}
	desc, _ := ui.Input("Description (optional)", "", "")
	args := []string{strings.TrimSpace(name), strings.TrimSpace(command)}
	if desc != "" {
		args = append(args, "--desc", desc)
	}
	return runSub("add", args...)
}

func runSub(name string, args ...string) error {
	constructors := map[string]func() *cobra.Command{
		"list": alias.NewListCmd, "tasks": project.NewTasksCmd, "stats": insights.NewStatsCmd, "suggest": shellcmd.NewSuggestCmd,
		"export": share.NewExportCmd, "add": alias.NewAddCmd, "edit": alias.NewEditCmd, "remove": alias.NewRemoveCmd, "copy": alias.NewCopyCmd,
	}
	build, ok := constructors[name]
	if !ok {
		return fmt.Errorf("unknown command %s", name)
	}
	return shared.Execute(build(), args...)
}
