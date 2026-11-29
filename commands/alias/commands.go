package alias

import "github.com/spf13/cobra"

func Commands() []*cobra.Command {
	return []*cobra.Command{
		NewAddCmd(),
		NewListCmd(),
		NewRemoveCmd(),
		NewShowCmd(),
		NewEditCmd(),
		NewRenameCmd(),
		NewCopyCmd(),
		NewUndoCmd(),
	}
}
