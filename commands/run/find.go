package run

import (
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/spf13/cobra"
)

func NewFindCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "find [search]",
		Aliases: []string{"search", "f"},
		Short:   "Search your aliases and tasks, then pick one to run",
		RunE: func(cmd *cobra.Command, args []string) error {
			return shared.PickAndRun(strings.Join(args, " "))
		},
	}
}
