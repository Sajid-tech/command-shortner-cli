package shared

import "github.com/spf13/cobra"

func Execute(c *cobra.Command, args ...string) error {
	c.SilenceErrors = true
	c.SilenceUsage = true
	c.SetArgs(args)
	return c.Execute()
}
