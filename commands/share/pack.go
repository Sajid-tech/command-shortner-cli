package share

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/packs"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewPackCmd() *cobra.Command {
	var show bool
	cmd := &cobra.Command{
		Use:     "pack [name]",
		Aliases: []string{"packs"},
		Short:   "Add a starter pack of handy aliases (git, docker, npm, k8s)",
		Example: "  boost pack            list packs\n  boost pack git --show see what's inside\n  boost pack git        add them",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				var rows [][]string
				for _, p := range packs.All() {
					rows = append(rows, []string{p.Name, strconv.Itoa(len(p.Aliases)), p.Desc})
				}
				fmt.Fprintln(ui.Out, ui.Table([]string{"Pack", "Aliases", "About"}, rows))
				fmt.Fprintln(ui.Out, ui.Dim.Render("  Add one with: boost pack <name>   (see inside first: boost pack <name> --show)"))
				return nil
			}
			p, ok := packs.Get(args[0])
			if !ok {
				return fmt.Errorf("no pack named %q (run boost pack to see them)", args[0])
			}
			ws := app.Get().WS()
			if show {
				var rows [][]string
				for _, name := range config.SortedKeys(p.Aliases) {
					status := ""
					if _, exists := ws.Global.Aliases[name]; exists {
						status = ui.Dim.Render("(you have one)")
					}
					rows = append(rows, []string{name, ui.Truncate(p.Aliases[name].Run.Default, 50), p.Aliases[name].Desc + " " + status})
				}
				fmt.Fprintln(ui.Out, ui.Table([]string{"Alias", "Command", "About"}, rows))
				return nil
			}
			st := app.Get().State()
			var added, kept []string
			for _, name := range config.SortedKeys(p.Aliases) {
				if _, exists := ws.Global.Aliases[name]; exists {
					kept = append(kept, name)
					continue
				}
				a := p.Aliases[name].Clone()
				a.Tags = append(a.Tags, "pack:"+p.Name)
				ws.Global.Aliases[name] = a
				st.MarkCreated(name)
				added = append(added, name)
			}
			if err := app.Get().Save(config.ScopeGlobal); err != nil {
				return err
			}
			_ = st.Save()
			ui.Success("Added %d alias(es) from the %s pack: %s", len(added), p.Name, strings.Join(added, ", "))
			shared.WarnClashes(added)
			if len(kept) > 0 {
				fmt.Fprintln(ui.Out, ui.Dim.Render("  Kept your own: "+strings.Join(kept, ", ")))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&show, "show", false, "show the aliases without adding them")
	return cmd
}
