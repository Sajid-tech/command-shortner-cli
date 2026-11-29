package alias

import (
	"fmt"
	"strings"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/engine"
	"github.com/Sajid-tech/command-shortner-cli/placeholder"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "show <alias>",
		Short:             "Show everything about an alias without running it",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: shared.CompleteAliases,
		RunE: func(cmd *cobra.Command, args []string) error {
			r := app.Get().Runner()
			t, err := r.Resolve(args[0])
			if err != nil {
				return shared.NotFound(args[0])
			}
			row := func(k, v string) {
				if v != "" {
					fmt.Fprintf(ui.Out, "  %-12s %s\n", ui.Dim.Render(k), v)
				}
			}
			fmt.Fprintln(ui.Out, ui.Accent.Render(t.Name))
			if t.Kind == engine.KindTask {
				row("type", "project task ("+t.Task.Source+")")
				row("command", t.Task.Command)
				row("about", t.Task.Desc)
				row("folder", t.Task.Dir)
			} else {
				a := t.Alias
				where := "your aliases (" + app.Get().WS().GlobalPath + ")"
				if t.Scope == config.ScopeProject {
					where = "project (" + app.Get().WS().ProjectPath + ")"
				}
				row("saved in", where)
				row("about", a.Desc)
				if a.IsWorkflow() {
					row("workflow", a.Summary())
				} else if a.Run.HasOSVariants() {
					for _, v := range a.Run.Variants() {
						row("run ("+v[0]+")", v[1])
					}
				} else {
					row("command", a.Run.Default)
				}
				if len(a.Tags) > 0 {
					row("tags", strings.Join(a.Tags, ", "))
				}
				row("folder", a.Cwd)
				for _, k := range config.SortedKeys(a.Env) {
					row("env", k+"="+a.Env[k])
				}
				if a.Confirm != "" {
					row("confirm", a.Confirm.Message("yes"))
				}
				if !a.Require.IsZero() {
					var parts []string
					if a.Require.Branch != "" {
						parts = append(parts, "branch "+a.Require.Branch)
					}
					if a.Require.CleanGit {
						parts = append(parts, "clean git")
					}
					for _, t := range a.Require.Tools {
						parts = append(parts, "tool "+t)
					}
					for _, f := range a.Require.Files {
						parts = append(parts, "file "+f)
					}
					for _, e := range a.Require.Env {
						parts = append(parts, "$"+e)
					}
					row("requires", strings.Join(parts, ", "))
				}
				var vars []string
				for _, v := range placeholder.Vars(a.Run.Current()) {
					s := v.Name
					if v.HasDefault {
						s += " (default " + v.Default + ")"
					}
					if v.Suggest != "" {
						s += " (picker)"
					}
					vars = append(vars, s)
				}
				row("asks for", strings.Join(vars, ", "))
				row("secrets", strings.Join(placeholder.Secrets(a.Run.Current()), ", "))
				if a.Log {
					row("logging", "on")
				}
				if a.Agent {
					row("AI agents", "allowed")
				}
			}
			st := app.Get().State().Stat(t.StatKey())
			if st.Runs > 0 {
				avg := time.Duration(st.TotalMs/int64(st.Runs)) * time.Millisecond
				row("used", fmt.Sprintf("%d times, last %s, average %s", st.Runs, ui.Ago(st.LastUsed), ui.FormatDuration(avg)))
			} else {
				row("used", "never")
			}
			return nil
		},
	}
}
