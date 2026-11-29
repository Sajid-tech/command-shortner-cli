package insights

import (
	"fmt"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

func NewCleanCmd() *cobra.Command {
	var days int
	cmd := &cobra.Command{
		Use:   "clean",
		Short: "Find aliases you haven't used in a long time and remove them",
		RunE: func(cmd *cobra.Command, args []string) error {
			ws := app.Get().WS()
			st := app.Get().State()
			cutoff := time.Now().Add(-time.Duration(days) * 24 * time.Hour)
			var stale []config.Entry
			for _, e := range ws.Entries() {
				if e.Scope != config.ScopeGlobal {
					continue
				}
				s := st.Stat(e.Name)
				if !s.LastUsed.IsZero() && s.LastUsed.Before(cutoff) {
					stale = append(stale, e)
				} else if s.LastUsed.IsZero() && !s.Created.IsZero() && s.Created.Before(cutoff) {
					stale = append(stale, e)
				}
			}
			if len(stale) == 0 {
				ui.Success("All your aliases were used in the last %d days. Nothing to clean!", days)
				return nil
			}
			opts := make([]ui.Option, len(stale))
			for i, e := range stale {
				opts[i] = ui.Option{Label: fmt.Sprintf("%-12s %s  %s", e.Name, ui.Dim.Render("last used "+ui.Ago(st.Stat(e.Name).LastUsed)), ui.Dim.Render(ui.Truncate(e.Alias.Summary(), 40))), Value: e.Name}
			}
			if !ui.IsInteractive() {
				fmt.Fprintf(ui.Out, "You haven't used these %d alias(es) in %d days:\n", len(stale), days)
				for _, o := range opts {
					fmt.Fprintln(ui.Out, "  "+o.Label)
				}
				fmt.Fprintln(ui.Out, ui.Dim.Render("Remove them with: boost remove <alias>..."))
				return nil
			}
			picked, err := ui.MultiSelect(fmt.Sprintf("You haven't used these %d alias(es) in %d days. Remove the selected ones?", len(stale), days), opts, true)
			if err != nil {
				return shared.DescribeRunError(err)
			}
			if len(picked) == 0 {
				return nil
			}
			for _, name := range picked {
				a := ws.Global.Aliases[name]
				data, _ := yaml.Marshal(a)
				st.PushTrash(storage.TrashItem{Name: name, Scope: string(config.ScopeGlobal), Path: ws.GlobalPath, Data: string(data), DeletedAt: time.Now()})
				delete(ws.Global.Aliases, name)
			}
			if err := app.Get().Save(config.ScopeGlobal); err != nil {
				return err
			}
			_ = st.Save()
			ui.Success("Removed %d alias(es). Bring one back with: boost undo <alias>", len(picked))
			return nil
		},
	}
	cmd.Flags().IntVar(&days, "days", 90, "how many days without use counts as old")
	return cmd
}
