package project

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

const initTemplate = `aliases:
  hello:
    run: echo "Hello, {{name=world}}!"
    desc: Example alias. Try "boost hello" or "boost hello name=Sam"
`

func NewInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Create a .boost.yaml in this folder to share aliases with your team",
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, _ := os.Getwd()
			for _, n := range config.ProjectFileNames {
				if _, err := os.Stat(filepath.Join(cwd, n)); err == nil {
					return fmt.Errorf("%s already exists here", n)
				}
			}
			content := initTemplate
			if ts := app.Get().Runner().Tasks(); len(ts) > 0 {
				content += "\nmcp:\n  allow:\n"
				count := 0
				for _, t := range ts {
					if t.Name == "test" || t.Name == "lint" || t.Name == "build" || t.Name == "check" {
						content += "    - " + t.Name + "\n"
						count++
					}
				}
				if count == 0 {
					content = initTemplate
				}
			}
			path := filepath.Join(cwd, ".boost.yaml")
			if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
				return err
			}
			ui.Success("Created %s", path)
			fmt.Fprintln(ui.Out, ui.Dim.Render("  Add aliases to it with: boost add <alias> \"<command>\" --project"))
			fmt.Fprintln(ui.Out, ui.Dim.Render("  Commit it to git so your team gets the same shortcuts."))
			return nil
		},
	}
}
