package alias

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewListCmd() *cobra.Command {
	var tag string
	var asJSON, project, global bool
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "Show all your aliases",
		RunE: func(cmd *cobra.Command, args []string) error {
			ws := app.Get().WS()
			var entries []config.Entry
			for _, e := range ws.Entries() {
				if tag != "" && !e.Alias.HasTag(tag) {
					continue
				}
				if project && e.Scope != config.ScopeProject || global && e.Scope != config.ScopeGlobal {
					continue
				}
				entries = append(entries, e)
			}
			if asJSON {
				type row struct {
					Name    string   `json:"name"`
					Scope   string   `json:"scope"`
					Command string   `json:"command"`
					Desc    string   `json:"desc,omitempty"`
					Tags    []string `json:"tags,omitempty"`
				}
				rows := []row{}
				for _, e := range entries {
					rows = append(rows, row{e.Name, string(e.Scope), e.Alias.Summary(), e.Alias.Desc, e.Alias.Tags})
				}
				data, _ := json.MarshalIndent(rows, "", "  ")
				fmt.Fprintln(ui.Out, string(data))
				return nil
			}
			if len(entries) == 0 {
				if tag != "" {
					ui.Warn("No aliases with tag %q", tag)
					return nil
				}
				fmt.Fprintln(ui.Out, ui.Yellow.Render("No aliases saved yet.")+" Add one: "+ui.Cyan.Render(`boost add gs "git status"`))
				return nil
			}
			printEntries(entries, ws)
			if n := len(app.Get().Runner().Tasks()); n > 0 && !project && !global && tag == "" {
				fmt.Fprintln(ui.Out, ui.Dim.Render(fmt.Sprintf("  + %d project task(s) found. See them with: boost tasks", n)))
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&tag, "tag", "t", "", "only show aliases with this tag")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print as JSON")
	cmd.Flags().BoolVarP(&project, "project", "p", false, "only project aliases")
	cmd.Flags().BoolVarP(&global, "global", "g", false, "only personal aliases")
	return cmd
}

func printEntries(entries []config.Entry, ws *config.Workspace) {
	width := ui.Width()
	cmdWidth := width - 50
	if cmdWidth < 30 {
		cmdWidth = 30
	}
	groups := []struct {
		scope config.Scope
		title string
	}{
		{config.ScopeProject, "Project aliases  " + ui.Dim.Render(relPath(ws.ProjectPath))},
		{config.ScopeGlobal, "Your aliases"},
	}
	for _, g := range groups {
		var rows [][]string
		for _, e := range entries {
			if e.Scope != g.scope {
				continue
			}
			desc := e.Alias.Desc
			if len(e.Alias.Tags) > 0 {
				desc = strings.TrimSpace(desc + " " + ui.Magenta.Render("#"+strings.Join(e.Alias.Tags, " #")))
			}
			rows = append(rows, []string{e.Name, ui.Truncate(e.Alias.Summary(), cmdWidth), desc})
		}
		if len(rows) == 0 {
			continue
		}
		fmt.Fprintln(ui.Out, ui.Accent.Render(g.title))
		fmt.Fprintln(ui.Out, ui.Table([]string{"Alias", "Command", "Description"}, rows))
	}
}

func relPath(p string) string {
	if p == "" {
		return ""
	}
	cwd, _ := os.Getwd()
	if rel, err := filepath.Rel(cwd, p); err == nil && !strings.HasPrefix(rel, "..") {
		return rel
	}
	return p
}
