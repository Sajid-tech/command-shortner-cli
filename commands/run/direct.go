package run

import (
	"github.com/spf13/cobra"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
)

func NewHasCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "__has <name>",
		Hidden: true,
		Args:   cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, _, ok := app.Get().WS().Lookup(args[0]); ok {
				return nil
			}
			return shared.ExitWith(1)
		},
	}
}

func NewDirectRunCmd() *cobra.Command {
	return &cobra.Command{
		Use:                "__run <alias> [args...]",
		Hidden:             true,
		Args:               cobra.MinimumNArgs(1),
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return shared.RunByName(args[0], args[1:], false)
		},
	}
}
