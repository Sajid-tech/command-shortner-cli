package ai

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/alias"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/engine"
	"github.com/Sajid-tech/command-shortner-cli/platform"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewAskCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ask <what you want to do>",
		Short: "Describe a task in plain English and get the command (uses Gemini, needs a free API key)",
		Example: `  boost ask "find all files bigger than 100MB"
  boost ask how do I see which process is using port 3000`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := aiClient()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(app.Get().Ctx, 2*time.Minute)
			defer cancel()
			stop := spinner("Asking Gemini...")
			s, err := client.Ask(ctx, strings.Join(args, " "))
			stop()
			if err != nil {
				return err
			}
			fmt.Fprintln(ui.Out, ui.Box("", ui.Green.Render("$ ")+s.Command))
			fmt.Fprintln(ui.Out, s.Explanation)
			if s.Dangerous {
				ui.Warn("Careful: this command can delete data or change your system.")
			}
			if !ui.IsInteractive() {
				return nil
			}
			choice, err := ui.Select("What next?", []ui.Option{
				{Label: "▶ Run it", Value: "run"},
				{Label: "＋ Save it as an alias", Value: "save"},
				{Label: "⧉ Copy it", Value: "copy"},
				{Label: "Nothing", Value: "none"},
			}, false)
			if err != nil {
				return nil
			}
			switch choice {
			case "run":
				return shared.RunTarget(engine.Target{Kind: engine.KindShell, Name: "ask", Shell: s.Command}, engine.Flags{}, nil, nil)
			case "save":
				name, err := ui.Input("Alias name", "", "")
				if err != nil || strings.TrimSpace(name) == "" {
					return nil
				}
				return shared.Execute(alias.NewAddCmd(), strings.TrimSpace(name), s.Command)
			case "copy":
				if err := platform.CopyToClipboard(s.Command); err != nil {
					return err
				}
				ui.Success("Copied")
			}
			return nil
		},
	}
}
