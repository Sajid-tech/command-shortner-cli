package shellcmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/suggest"
	"github.com/Sajid-tech/command-shortner-cli/suggest/history"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewSaveLastCmd() *cobra.Command {
	var pick, project bool
	cmd := &cobra.Command{
		Use:     "save-last [alias]",
		Aliases: []string{"save"},
		Short:   "Save the command you just ran as an alias",
		Example: "  docker compose logs -f --tail=100 api\n  boost save-last dlogs\n  boost save-last --pick     (choose from your recent commands)",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			recent := history.LastCommands(storage.CommandLog(), 15)
			if len(recent) == 0 {
				return fmt.Errorf("could not find your last command. Turn on the shell hook for reliable results: eval \"$(boost shell)\"")
			}
			if _, err := os.Stat(storage.CommandLog()); err != nil && filepath.Base(os.Getenv("SHELL")) == "bash" {
				ui.Warn("bash only saves history when the shell exits. For up-to-date results add: eval \"$(boost shell bash)\"")
			}
			command := recent[0]
			if pick {
				if !ui.IsInteractive() {
					return fmt.Errorf("--pick needs a terminal")
				}
				opts := make([]ui.Option, len(recent))
				for i, c := range recent {
					opts[i] = ui.Option{Label: ui.Truncate(c, 90), Value: c}
				}
				c, err := ui.Select("Which command?", opts, true)
				if err != nil {
					return shared.DescribeRunError(err)
				}
				command = c
			}
			scope, err := shared.ScopeFromFlags(project, false)
			if err != nil {
				return err
			}
			ws := app.Get().WS()
			name := ""
			if len(args) == 1 {
				name = args[0]
			} else {
				used := map[string]bool{}
				for _, n := range ws.Names() {
					used[n] = true
				}
				proposed := suggest.NameFor(command, used)
				if !ui.IsInteractive() {
					return fmt.Errorf("give an alias name: boost save-last %s", proposed)
				}
				fmt.Fprintln(ui.Out, ui.Dim.Render("Last command: ")+command)
				v, err := ui.Input("Alias name", proposed, proposed)
				if err != nil {
					return shared.DescribeRunError(err)
				}
				name = strings.TrimSpace(v)
			}
			if err := domain.ValidateName(name); err != nil {
				return err
			}
			name, err = shared.ChooseName(name, func(n string) bool { _, ok := ws.LookupIn(n, scope); return ok })
			if err != nil {
				return err
			}
			if _, exists := ws.LookupIn(name, scope); exists {
				return fmt.Errorf("alias %q already exists", name)
			}
			f, _ := ws.File(scope)
			f.Aliases[name] = &domain.Alias{Run: domain.RunSpec{Default: command}}
			if err := app.Get().Save(scope); err != nil {
				return err
			}
			st := app.Get().State()
			st.MarkCreated(name)
			_ = st.Save()
			ui.Success("Saved %q → %s", name, command)
			return nil
		},
	}
	cmd.Flags().BoolVar(&pick, "pick", false, "choose from your recent commands")
	cmd.Flags().BoolVarP(&project, "project", "p", false, "save to this project's .boost.yaml")
	return cmd
}
