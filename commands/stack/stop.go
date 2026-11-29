package stack

import (
	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/stack"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewStopCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stop [service...]",
		Short: "Stop stack services (all of them if none given)",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := stack.New(app.Get().WS())
			if err != nil {
				return err
			}
			stopped, err := s.Stop(args)
			for _, n := range stopped {
				ui.Success("Stopped %s", n)
			}
			if err != nil {
				return err
			}
			if len(stopped) == 0 {
				ui.Info("Nothing was running")
			}
			return nil
		},
	}
}
