package project

import (
	"fmt"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewTasksCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "tasks",
		Short: "List tasks found in this project (npm, make, just, cargo, go, docker...)",
		Long: `boost finds tasks from package.json, Makefile, justfile, Taskfile.yml, deno.json,
composer.json, pyproject.toml, Cargo.toml, go.mod and docker-compose files.
Run any of them with: boost <task>  (or boost npm:dev to pick a specific tool).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ts := app.Get().Runner().Tasks()
			if len(ts) == 0 {
				ui.Warn("No tasks found in this folder.")
				fmt.Fprintln(ui.Out, ui.Dim.Render("  boost looks for package.json, Makefile, justfile, Taskfile.yml, Cargo.toml, go.mod, pyproject.toml, composer.json, deno.json and docker-compose files."))
				return nil
			}
			if asJSON {
				fmt.Fprint(ui.Out, "[")
				for i, t := range ts {
					if i > 0 {
						fmt.Fprint(ui.Out, ",")
					}
					fmt.Fprintf(ui.Out, "\n  {\"name\": %q, \"source\": %q, \"command\": %q}", t.Name, t.Source, t.Command)
				}
				fmt.Fprintln(ui.Out, "\n]")
				return nil
			}
			var rows [][]string
			seen := map[string]bool{}
			for _, t := range ts {
				name := t.Name
				if seen[name] {
					name = t.Qualified()
				}
				seen[t.Name] = true
				desc := t.Desc
				if desc == t.Command {
					desc = ""
				}
				rows = append(rows, []string{name, ui.Magenta.Render(t.Source), ui.Truncate(t.Command, 40), ui.Truncate(desc, 40)})
			}
			fmt.Fprintln(ui.Out, ui.Accent.Render("Project tasks  ")+ui.Dim.Render(ts[0].Dir))
			fmt.Fprintln(ui.Out, ui.Table([]string{"Task", "Tool", "Command", "About"}, rows))
			fmt.Fprintln(ui.Out, ui.Dim.Render("  Run one with: boost <task>"))
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print as JSON")
	return cmd
}
