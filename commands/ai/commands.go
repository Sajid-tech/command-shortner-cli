package ai

import "github.com/spf13/cobra"

func Commands() []*cobra.Command {
	return []*cobra.Command{
		NewAskCmd(),
		NewExplainCmd(),
		NewFixCmd(),
		NewMCPCmd(),
	}
}
