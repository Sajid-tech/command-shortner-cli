package project

import (
	"fmt"
	"os"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/checks"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/engine"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewSetupCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Get this project ready: run the checks, then the setup steps",
		RunE: func(cmd *cobra.Command, args []string) error {
			s := app.Get().WS().Setup()
			if s == nil || (len(s.Steps) == 0 && len(s.Check) == 0) {
				return fmt.Errorf("no setup section found in .boost.yaml (see boost doctor for an example)")
			}
			dir := setupDir()
			if len(s.Check) > 0 {
				fmt.Fprintln(ui.Out, ui.Accent.Render("🩺 Before setup"))
				printChecks(checks.Doctor(s.Check, dir))
			}
			r := app.Get().Runner()
			for i, step := range s.Steps {
				fmt.Fprintln(ui.ErrOut, ui.Magenta.Render(fmt.Sprintf("━━ [%d/%d] %s", i+1, len(s.Steps), step)))
				t, err := r.Resolve(step)
				if err != nil {
					t = engine.Target{Kind: engine.KindShell, Name: step, Shell: step}
				}
				if t.Kind == engine.KindShell {
					t.Name = step
				}
				oldDir, _ := os.Getwd()
				_ = os.Chdir(dir)
				res, err := r.Run(app.Get().Ctx, t, engine.Request{Flags: engine.Flags{Yes: yes, Silent: true}})
				_ = os.Chdir(oldDir)
				if err != nil {
					return shared.DescribeRunError(err)
				}
				if res.ExitCode != 0 {
					ui.Error("Setup stopped at step %d: %s", i+1, step)
					return shared.ExitWith(res.ExitCode)
				}
			}
			if len(s.Check) > 0 {
				fmt.Fprintln(ui.Out, ui.Accent.Render("🩺 After setup"))
				if failed := printChecks(checks.Doctor(s.Check, dir)); failed > 0 {
					ui.Warn("Setup finished, but %d check(s) still fail. These need a manual fix.", failed)
					return shared.ExitWith(1)
				}
			}
			ui.Success("Project is ready!")
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "don't ask before risky steps")
	return cmd
}
