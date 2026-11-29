package alias

import (
	"fmt"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

func NewUndoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "undo [alias]",
		Short: "Bring back the last removed alias",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := ""
			if len(args) == 1 {
				name = args[0]
			}
			st := app.Get().State()
			item, ok := st.PopTrash(name)
			if !ok {
				if name != "" {
					return fmt.Errorf("%q is not in the recently removed list", name)
				}
				return fmt.Errorf("nothing to undo")
			}
			var a domain.Alias
			if err := yaml.Unmarshal([]byte(item.Data), &a); err != nil {
				return err
			}
			ws := app.Get().WS()
			scope := config.ScopeGlobal
			if item.Scope == string(config.ScopeProject) {
				if ws.ProjectPath == item.Path {
					scope = config.ScopeProject
				} else {
					ui.Warn("%q came from %s; restoring it to your personal aliases instead", item.Name, item.Path)
				}
			}
			if _, exists := ws.LookupIn(item.Name, scope); exists {
				return fmt.Errorf("an alias named %q already exists", item.Name)
			}
			f, _ := ws.File(scope)
			f.Aliases[item.Name] = &a
			if err := app.Get().Save(scope); err != nil {
				return err
			}
			_ = st.Save()
			ui.Success("Restored %q → %s", item.Name, a.Summary())
			return nil
		},
	}
}
