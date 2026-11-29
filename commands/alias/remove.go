package alias

import (
	"fmt"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

func NewRemoveCmd() *cobra.Command {
	var project, global bool
	cmd := &cobra.Command{
		Use:               "remove <alias>...",
		Aliases:           []string{"rm", "delete"},
		Short:             "Delete one or more aliases (undo with boost undo)",
		Args:              cobra.MinimumNArgs(1),
		ValidArgsFunction: shared.CompleteAliases,
		RunE: func(cmd *cobra.Command, args []string) error {
			ws := app.Get().WS()
			st := app.Get().State()
			changed := map[config.Scope]bool{}
			failed := false
			for _, name := range args {
				scope := config.Scope("")
				switch {
				case project:
					scope = config.ScopeProject
				case global:
					scope = config.ScopeGlobal
				default:
					if _, s, ok := ws.Lookup(name); ok {
						scope = s
					}
				}
				a, ok := ws.LookupIn(name, scope)
				if scope == "" || !ok {
					ui.Error("Alias %q not found", name)
					failed = true
					continue
				}
				data, _ := yaml.Marshal(a)
				f, path := ws.File(scope)
				st.PushTrash(storage.TrashItem{Name: name, Scope: string(scope), Path: path, Data: string(data), DeletedAt: time.Now()})
				delete(f.Aliases, name)
				changed[scope] = true
				ui.Success("Removed %q", name)
			}
			for scope := range changed {
				if err := app.Get().Save(scope); err != nil {
					return err
				}
			}
			_ = st.Save()
			if len(changed) > 0 {
				fmt.Fprintln(ui.Out, ui.Dim.Render("  Changed your mind? boost undo"))
			}
			if failed {
				return shared.ExitWith(1)
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&project, "project", "p", false, "remove from .boost.yaml")
	cmd.Flags().BoolVarP(&global, "global", "g", false, "remove from your personal aliases")
	return cmd
}
