package stack

import (
	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/stack"
	"github.com/spf13/cobra"
)

func NewUpCmd() *cobra.Command {
	var detach bool
	cmd := &cobra.Command{
		Use:   "up [service...]",
		Short: "Start your whole dev stack (from the stack: section) in one terminal",
		Example: `  boost up            start everything, Ctrl+C stops everything
  boost up api web    start only these (and what they wait for)
  boost up -d         start in the background`,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := stack.New(app.Get().WS())
			if err != nil {
				return err
			}
			return s.Up(app.Get().Ctx, args, detach)
		},
	}
	cmd.Flags().BoolVarP(&detach, "detach", "d", false, "run in the background")
	return cmd
}
