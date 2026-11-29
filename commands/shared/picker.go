package shared

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/engine"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

type PickItem struct {
	target engine.Target
	label  string
	search string
}

func PickItems() []PickItem {
	r := app.Get().Runner()
	var items []PickItem
	width := ui.Width() - 10
	for _, e := range app.Get().WS().Entries() {
		detail := e.Alias.Desc
		if detail == "" {
			detail = e.Alias.Summary()
		}
		label := fmt.Sprintf("%-14s %s", e.Name, ui.Dim.Render(ui.Truncate(detail, width-16)))
		if e.Scope == config.ScopeProject {
			label = fmt.Sprintf("%-14s %s %s", e.Name, ui.Cyan.Render("●"), ui.Dim.Render(ui.Truncate(detail, width-18)))
		}
		items = append(items, PickItem{
			target: engine.Target{Kind: engine.KindAlias, Name: e.Name, Alias: e.Alias, Scope: e.Scope},
			label:  label,
			search: e.Name + " " + detail + " " + strings.Join(e.Alias.Tags, " "),
		})
	}
	seen := map[string]bool{}
	for _, e := range app.Get().WS().Entries() {
		seen[e.Name] = true
	}
	for _, t := range r.Tasks() {
		name := t.Name
		if seen[name] {
			name = t.Qualified()
		}
		seen[name] = true
		label := fmt.Sprintf("%-14s %s %s", name, ui.Magenta.Render(t.Source), ui.Dim.Render(ui.Truncate(t.Command, width-24)))
		items = append(items, PickItem{
			target: engine.Target{Kind: engine.KindTask, Name: name, Task: t},
			label:  label,
			search: name + " " + t.Source + " " + t.Command + " " + t.Desc,
		})
	}
	st := app.Get().State()
	sort.SliceStable(items, func(i, j int) bool {
		return st.Stat(items[i].target.StatKey()).LastUsed.After(st.Stat(items[j].target.StatKey()).LastUsed)
	})
	return items
}

func PickAndRun(query string) error {
	if !ui.IsInteractive() {
		return fmt.Errorf("the picker needs an interactive terminal")
	}
	items := PickItems()
	if query != "" {
		var filtered []PickItem
		q := strings.ToLower(query)
		for _, it := range items {
			if strings.Contains(strings.ToLower(it.search), q) {
				filtered = append(filtered, it)
			}
		}
		items = filtered
	}
	if len(items) == 0 {
		if query != "" {
			ui.Warn("Nothing matches %q", query)
		} else {
			ui.Warn("No aliases or tasks yet. Add one: boost add <alias> \"<command>\"")
		}
		return nil
	}
	opts := make([]ui.Option, len(items))
	for i, it := range items {
		opts[i] = ui.Option{Label: it.label, Value: fmt.Sprint(i)}
	}
	choice, err := ui.Select("Run a command  (type to search, ↑↓ to move, enter to run)", opts, true)
	if err != nil {
		return nil
	}
	var idx int
	fmt.Sscan(choice, &idx)
	return RunTarget(items[idx].target, engine.Flags{}, nil, nil)
}
