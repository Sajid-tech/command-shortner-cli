package share

import (
	"fmt"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/transfer"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

func NewImportCmd() *cobra.Command {
	var overwrite, skip, fromShell, project bool
	cmd := &cobra.Command{
		Use:   "import [file]",
		Short: "Load aliases from a JSON/YAML file, or from your shell (--from-shell)",
		Example: `  boost import boost-commands.json
  boost import team-aliases.yaml --overwrite
  boost import --from-shell        (reads aliases from ~/.bashrc, ~/.zshrc, fish config)`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			scope, err := shared.ScopeFromFlags(project, false)
			if err != nil {
				return err
			}
			incoming := map[string]*domain.Alias{}
			if fromShell {
				found := transfer.ReadShellAliases(transfer.ShellRCFiles())
				if len(found) == 0 {
					ui.Warn("No aliases found in your shell config files")
					return nil
				}
				chosen := map[string]bool{}
				if ui.IsInteractive() {
					opts := make([]ui.Option, len(found))
					for i, a := range found {
						opts[i] = ui.Option{Label: fmt.Sprintf("%-12s %s", a.Name, ui.Dim.Render(ui.Truncate(a.Command, 60))), Value: a.Name}
					}
					picked, err := ui.MultiSelect(fmt.Sprintf("Found %d shell aliases. Pick the ones to import (space to toggle)", len(found)), opts, true)
					if err != nil {
						return shared.DescribeRunError(err)
					}
					for _, p := range picked {
						chosen[p] = true
					}
				} else {
					for _, a := range found {
						chosen[a.Name] = true
					}
				}
				for _, a := range found {
					if chosen[a.Name] {
						incoming[a.Name] = &domain.Alias{Run: domain.RunSpec{Default: a.Command}, Tags: domain.StringList{"shell"}}
					}
				}
			} else {
				if len(args) == 0 {
					return fmt.Errorf("give a file to import, or use --from-shell")
				}
				parsed, err := transfer.ParseFile(args[0])
				if err != nil {
					return err
				}
				for _, s := range parsed.Skipped {
					ui.Warn("Skipped %q (invalid name or empty command)", s)
				}
				incoming = parsed.Aliases
			}
			ws := app.Get().WS()
			f, _ := ws.File(scope)
			st := app.Get().State()
			added, replaced, skipped := 0, 0, 0
			applyAll := ""
			for _, name := range config.SortedKeys(incoming) {
				a := incoming[name]
				if existing, ok := f.Aliases[name]; ok {
					oldData, _ := yaml.Marshal(existing)
					newData, _ := yaml.Marshal(a)
					if string(oldData) == string(newData) {
						skipped++
						continue
					}
					decision := "skip"
					switch {
					case overwrite:
						decision = "overwrite"
					case skip:
						decision = "skip"
					case applyAll != "":
						decision = applyAll
					case ui.IsInteractive():
						choice, err := ui.Select(fmt.Sprintf("%q already exists.\n  now: %s\n  new: %s", name, existing.Summary(), a.Summary()), []ui.Option{
							{Label: "Keep mine", Value: "skip"},
							{Label: "Replace with the new one", Value: "overwrite"},
							{Label: "Keep mine for all conflicts", Value: "skip-all"},
							{Label: "Replace all conflicts", Value: "overwrite-all"},
						}, false)
						if err != nil {
							return shared.DescribeRunError(err)
						}
						decision = strings.TrimSuffix(choice, "-all")
						if strings.HasSuffix(choice, "-all") {
							applyAll = decision
						}
					}
					if decision == "skip" {
						skipped++
						continue
					}
					replaced++
				} else {
					added++
				}
				f.Aliases[name] = a
				st.MarkCreated(name)
			}
			if err := app.Get().Save(scope); err != nil {
				return err
			}
			_ = st.Save()
			ui.Success("Imported: %d new, %d replaced, %d skipped", added, replaced, skipped)
			shared.WarnClashes(config.SortedKeys(incoming))
			if skipped > 0 && !overwrite && !ui.IsInteractive() {
				fmt.Fprintln(ui.Out, ui.Dim.Render("  Use --overwrite to replace aliases that already exist."))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&overwrite, "overwrite", false, "replace aliases that already exist")
	cmd.Flags().BoolVar(&skip, "skip", false, "keep aliases that already exist")
	cmd.Flags().BoolVar(&fromShell, "from-shell", false, "import aliases from your shell config files")
	cmd.Flags().BoolVarP(&project, "project", "p", false, "import into this project's .boost.yaml")
	return cmd
}
