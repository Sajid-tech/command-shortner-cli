package insights

import "github.com/spf13/cobra"

func Commands() []*cobra.Command {
	return []*cobra.Command{
		NewStatsCmd(),
		NewHistoryCmd(),
		NewCleanCmd(),
	}
}
