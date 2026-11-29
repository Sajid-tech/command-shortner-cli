package alias

import (
	"fmt"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewRenameCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "rename <old> <new>",
		Aliases:           []string{"mv"},
		Short:             "Rename an alias",
		Args:              cobra.ExactArgs(2),
		ValidArgsFunction: shared.CompleteAliases,
		RunE: func(cmd *cobra.Command, args []string) error {
			oldName, newName := args[0], args[1]
			if err := domain.ValidateName(newName); err != nil {
				return err
			}
			ws := app.Get().WS()
			a, scope, ok := ws.Lookup(oldName)
			if !ok {
				return shared.NotFound(oldName)
			}
			newName, err := shared.ChooseName(newName, func(n string) bool { _, ok := ws.LookupIn(n, scope); return ok })
			if err != nil {
				return err
			}
			if _, exists := ws.LookupIn(newName, scope); exists {
				return fmt.Errorf("alias %q already exists", newName)
			}
			f, _ := ws.File(scope)
			f.Aliases[newName] = a
			delete(f.Aliases, oldName)
			if err := app.Get().Save(scope); err != nil {
				return err
			}
			st := app.Get().State()
			st.Rename(oldName, newName)
			_ = st.Save()
			ui.Success("Renamed %q → %q", oldName, newName)
			return nil
		},
	}
}
