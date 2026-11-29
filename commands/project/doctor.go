package project

import (
	"fmt"
	"os"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/checks"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func printChecks(results []checks.Result) int {
	failed := 0
	for _, r := range results {
		if r.OK {
			fmt.Fprintln(ui.Out, ui.Green.Render("  ✔ ")+r.Name+ui.Dim.Render("  "+r.Detail))
		} else {
			failed++
			fmt.Fprintln(ui.Out, ui.Red.Render("  ✖ ")+r.Name+ui.Red.Render("  "+r.Detail))
		}
	}
	return failed
}

func setupDir() string {
	if d := app.Get().WS().ProjectDir; d != "" {
		return d
	}
	d, _ := os.Getwd()
	return d
}

func NewDoctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check that this project's tools and files are ready (from setup: check:)",
		RunE: func(cmd *cobra.Command, args []string) error {
			s := app.Get().WS().Setup()
			if s == nil || len(s.Check) == 0 {
				ui.Warn("No checks defined. Add them to .boost.yaml, for example:")
				fmt.Fprintln(ui.Out, ui.Dim.Render("  setup:\n    check:\n      node: \">=20\"\n      docker: running\n      files: .env\n    steps:\n      - npm install\n      - cp .env.example .env"))
				return nil
			}
			fmt.Fprintln(ui.Out, ui.Accent.Render("🩺 Checking your setup"))
			if failed := printChecks(checks.Doctor(s.Check, setupDir())); failed > 0 {
				msg := fmt.Sprintf("%d problem(s) found.", failed)
				if len(s.Steps) > 0 {
					msg += " Try: boost setup"
				}
				ui.Error("%s", msg)
				return shared.ExitWith(1)
			}
			ui.Success("Everything looks good!")
			return nil
		},
	}
}
