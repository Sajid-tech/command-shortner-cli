package ai

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/engine"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewExplainCmd() *cobra.Command {
	return &cobra.Command{
		Use:                "explain <alias or command>",
		Short:              "Explain an alias or command in plain English (uses Gemini)",
		Example:            "  boost explain deploy\n  boost explain 'tar -xzvf archive.tar.gz -C /tmp'",
		Args:               cobra.MinimumNArgs(1),
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if args[0] == "-h" || args[0] == "--help" {
				return cmd.Help()
			}
			command := strings.Join(args, " ")
			if len(args) == 1 {
				if t, err := app.Get().Runner().Resolve(args[0]); err == nil {
					if t.Kind == engine.KindAlias && t.Alias.IsWorkflow() {
						var parts []string
						for _, step := range t.Alias.Steps {
							for _, n := range step {
								if st, err := app.Get().Runner().Resolve(n); err == nil {
									parts = append(parts, n+": "+st.Template(false))
								} else {
									parts = append(parts, n)
								}
							}
						}
						command = "A workflow that runs these steps in order:\n" + strings.Join(parts, "\n")
					} else {
						command = t.Template(false)
					}
				}
			}
			client, err := aiClient()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(app.Get().Ctx, 2*time.Minute)
			defer cancel()
			stop := spinner("Asking Gemini...")
			text, err := client.Explain(ctx, command)
			stop()
			if err != nil {
				return err
			}
			fmt.Fprintln(ui.Out, ui.Dim.Render("$ "+ui.Truncate(command, ui.Width()-4)))
			fmt.Fprintln(ui.Out, text)
			return nil
		},
	}
}
