package run

import "github.com/spf13/cobra"

func Commands() []*cobra.Command {
	return []*cobra.Command{
		NewRunCmd(),
		NewFindCmd(),
		NewChainCmd(),
		NewAgainCmd(),
		NewInteractiveCmd(),
		NewHasCmd(),
		NewDirectRunCmd(),
		NewFunctionsCmd(),
	}
}
