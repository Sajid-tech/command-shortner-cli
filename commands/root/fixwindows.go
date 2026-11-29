package root

import (
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewFixWindowsCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "fix-windows",
		Hidden: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			ui.Success("Not needed anymore! boost v3 works in PowerShell and CMD out of the box.")
			return nil
		},
	}
}
