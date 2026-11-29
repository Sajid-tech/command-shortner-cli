package ai

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewFixCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "fix",
		Short: "Explain why your last boost command failed and how to fix it (uses Gemini)",
		RunE: func(cmd *cobra.Command, args []string) error {
			last, ok := storage.LastFailed()
			if !ok {
				ui.Success("No failed boost commands found. 🎉")
				return nil
			}
			output := ""
			if last.LogFile != "" {
				if data, err := os.ReadFile(last.LogFile); err == nil {
					output = string(data)
					if len(output) > 6000 {
						output = output[len(output)-6000:]
					}
				}
			}
			fmt.Fprintln(ui.Out, ui.Dim.Render(fmt.Sprintf("Last failure: %s (exit %d, %s)", last.Name, last.ExitCode, ui.Ago(last.Time))))
			client, err := aiClient()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(app.Get().Ctx, 2*time.Minute)
			defer cancel()
			stop := spinner("Asking Gemini...")
			text, err := client.Fix(ctx, last.Command, last.ExitCode, output)
			stop()
			if err != nil {
				return err
			}
			fmt.Fprintln(ui.Out, text)
			if output == "" {
				fmt.Fprintln(ui.Out, ui.Dim.Render("\nTip: run with --log next time so boost fix can read the error output."))
			}
			return nil
		},
	}
}
