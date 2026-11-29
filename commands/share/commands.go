package share

import "github.com/spf13/cobra"

func Commands() []*cobra.Command {
	return []*cobra.Command{
		NewExportCmd(),
		NewImportCmd(),
		NewPackCmd(),
		NewSyncCmd(),
	}
}
