package run

import (
	"fmt"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/engine"
	"github.com/spf13/cobra"
)

func NewChainCmd() *cobra.Command {
	var silent, yes, cont bool
	var env string
	cmd := &cobra.Command{
		Use:     "chain-alias <alias,alias,...>",
		Aliases: []string{"chain"},
		Short:   "Run several aliases one after another",
		Example: "  boost chain-alias build,test,deploy\n  boost chain-alias \"lint+test,build\"   (lint and test run at the same time)\n  boost add release --chain build,test,deploy   (save it as a workflow)",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			steps := domain.ParseChain(args[0])
			if len(steps) == 0 {
				return fmt.Errorf("no aliases given")
			}
			r := app.Get().Runner()
			for _, s := range steps {
				for _, n := range s {
					if _, err := r.Resolve(n); err != nil {
						return shared.NotFound(n)
					}
				}
			}
			t := engine.Target{
				Kind:  engine.KindAlias,
				Name:  "chain",
				Alias: &domain.Alias{Steps: steps, ContinueOnError: cont},
				Scope: config.ScopeGlobal,
			}
			return shared.RunTarget(t, engine.Flags{Silent: silent, Yes: yes, Env: env}, nil, nil)
		},
	}
	cmd.Flags().BoolVarP(&silent, "silent", "s", false, "don't print each command")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "skip confirmation questions")
	cmd.Flags().BoolVar(&cont, "continue-on-error", false, "keep going when one fails")
	cmd.Flags().StringVarP(&env, "env", "e", "", "environment profile to use")
	return cmd
}
