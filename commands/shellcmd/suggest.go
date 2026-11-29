package shellcmd

import (
	"fmt"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/suggest"
	"github.com/Sajid-tech/command-shortner-cli/suggest/history"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewSuggestCmd() *cobra.Command {
	var min int
	cmd := &cobra.Command{
		Use:   "suggest",
		Short: "Find long commands you type often and save them as aliases",
		RunE: func(cmd *cobra.Command, args []string) error {
			cmds, source := history.ReadRecent(storage.CommandLog(), 20000)
			if len(cmds) == 0 {
				ui.Warn("Could not read your shell history.")
				fmt.Fprintln(ui.Out, ui.Dim.Render("  Turn on smart suggestions by adding this to your shell config: eval \"$(boost shell)\""))
				return nil
			}
			existing, names := map[string]bool{}, map[string]bool{}
			for _, e := range app.Get().WS().Entries() {
				existing[e.Alias.Run.Current()] = true
				names[e.Name] = true
			}
			sugs := suggest.Analyze(cmds, existing, names, min)
			if len(sugs) > 15 {
				sugs = sugs[:15]
			}
			if len(sugs) == 0 {
				ui.Success("No repeated long commands found (checked %s). Nice!", source)
				return nil
			}
			fmt.Fprintln(ui.Out, ui.Accent.Render("💡 Commands you type a lot")+ui.Dim.Render("  (from "+source+")"))
			if !ui.IsInteractive() {
				for _, s := range sugs {
					fmt.Fprintf(ui.Out, "  %3d×  boost add %s %s\n", s.Count, s.Name, quoteForShell(s.Command))
				}
				return nil
			}
			opts := make([]ui.Option, len(sugs))
			for i, s := range sugs {
				opts[i] = ui.Option{Label: fmt.Sprintf("%3d×  %-8s %s", s.Count, s.Name, ui.Truncate(s.Command, 70)), Value: fmt.Sprint(i)}
			}
			picked, err := ui.MultiSelect("Pick the ones to save as aliases (space to toggle, enter to save)", opts, false)
			if err != nil {
				return shared.DescribeRunError(err)
			}
			ws := app.Get().WS()
			st := app.Get().State()
			for _, p := range picked {
				var i int
				fmt.Sscan(p, &i)
				s := sugs[i]
				name, err := ui.Input("Alias name for: "+ui.Truncate(s.Command, 60), s.Name, s.Name)
				if err != nil {
					break
				}
				name = strings.TrimSpace(name)
				if name == "" {
					name = s.Name
				}
				if err := domain.ValidateName(name); err != nil {
					ui.Error("%v", err)
					continue
				}
				if _, exists := ws.Global.Aliases[name]; exists {
					ui.Error("%q already exists, skipped", name)
					continue
				}
				ws.Global.Aliases[name] = &domain.Alias{Run: domain.RunSpec{Default: s.Command}}
				st.MarkCreated(name)
				ui.Success("Saved %q → %s", name, s.Command)
			}
			if err := app.Get().Save(config.ScopeGlobal); err != nil {
				return err
			}
			_ = st.Save()
			return nil
		},
	}
	cmd.Flags().IntVar(&min, "min", 3, "minimum number of times a command was typed")
	return cmd
}

func quoteForShell(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
