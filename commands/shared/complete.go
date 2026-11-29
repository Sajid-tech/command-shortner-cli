package shared

import (
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func CompleteTargets(prefix string) []string {
	var out []string
	for _, e := range app.Get().WS().Entries() {
		if strings.HasPrefix(e.Name, prefix) {
			desc := e.Alias.Desc
			if desc == "" {
				desc = e.Alias.Summary()
			}
			out = append(out, e.Name+"\t"+ui.Truncate(desc, 60))
		}
	}
	for _, t := range app.Get().Runner().Tasks() {
		if strings.HasPrefix(t.Name, prefix) {
			out = append(out, t.Name+"\t"+t.Source+": "+ui.Truncate(t.Command, 50))
		}
	}
	return out
}

func CompleteAliases(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	var out []string
	for _, e := range app.Get().WS().Entries() {
		if strings.HasPrefix(e.Name, toComplete) {
			out = append(out, e.Name+"\t"+ui.Truncate(e.Alias.Summary(), 60))
		}
	}
	return out, cobra.ShellCompDirectiveNoFileComp
}
