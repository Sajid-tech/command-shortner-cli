package run

import (
	"github.com/spf13/cobra"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/suggest/hooks"
)

func NewFunctionsCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "__functions <shell>",
		Hidden: true,
		Args:   cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var names []string
			for _, e := range app.Get().WS().Entries() {
				names = append(names, e.Name)
			}
			out, err := hooks.Functions(args[0], names)
			if err != nil {
				return err
			}
			_, err = cmd.OutOrStdout().Write([]byte(out))
			return err
		},
	}
}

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
