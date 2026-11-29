package shared

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

const CharsPerSecond = 5.0

func SavedChars() (int64, map[string]int64) {
	st := app.Get().State()
	ws := app.Get().WS()
	per := map[string]int64{}
	var total int64
	for name, s := range st.Stats {
		if s.Runs == 0 {
			continue
		}
		full := ""
		if a, _, ok := ws.Lookup(name); ok {
			if a.IsWorkflow() {
				for _, step := range a.Steps {
					for _, n := range step {
						if sa, _, ok := ws.Lookup(n); ok {
							full += sa.Run.Current() + " && "
						} else {
							full += n + " && "
						}
					}
				}
			} else {
				full = a.Run.Current()
			}
		} else if strings.Contains(name, ":") {
			if t, ok := TaskByName(name); ok {
				full = t.Command
			}
		}
		saved := int64(len(full) - len("boost "+name))
		if saved <= 0 {
			continue
		}
		per[name] = saved * int64(s.Runs)
		total += per[name]
	}
	return total, per
}

func TimeSavedLine() string {
	total, _ := SavedChars()
	if total == 0 {
		return "type to search"
	}
	return fmt.Sprintf("saved you ~%s of typing", ui.FormatDuration(time.Duration(float64(total)/CharsPerSecond)*time.Second))
}

func TopAliases(n int) []string {
	st := app.Get().State()
	ws := app.Get().WS()
	type kv struct {
		name string
		runs int
	}
	var list []kv
	for name, s := range st.Stats {
		if _, _, ok := ws.Lookup(name); ok && s.Runs > 0 {
			list = append(list, kv{name, s.Runs})
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].runs > list[j].runs })
	var out []string
	for i := 0; i < len(list) && i < n; i++ {
		out = append(out, fmt.Sprintf("boost %-10s %s", list[i].name, ui.Dim.Render(fmt.Sprintf("%d runs", list[i].runs))))
	}
	return out
}
