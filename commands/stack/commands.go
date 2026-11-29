package stack

import "github.com/spf13/cobra"

func Commands() []*cobra.Command {
	return []*cobra.Command{
		NewUpCmd(),
		NewPsCmd(),
		NewStopCmd(),
		NewLogsCmd(),
	}
}
