package root

import (
	"fmt"
	"os"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/suggest"
	"github.com/Sajid-tech/command-shortner-cli/suggest/history"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/Sajid-tech/command-shortner-cli/update"
)

var quietCommands = map[string]bool{"mcp": true, "shell": true, "completion": true, "__complete": true, "__completeNoDesc": true, "help": true, "__has": true, "__functions": true, "__welcome": true}

func afterCommand(name string) {
	a := app.Get()
	if quietCommands[name] || !a.Loaded() || !ui.IsInteractive() {
		return
	}
	st := a.State()
	maybeUpdate(st, a.Version, a.WS().Settings().UpdateCheckEnabled())
	maybeTip(st)
}

func maybeUpdate(st *storage.State, current string, enabled bool) {
	if !enabled || os.Getenv("BOOST_NO_UPDATE_CHECK") != "" || current == "" || current == "dev" {
		return
	}
	c := update.Checker{Current: current}
	if !c.Due(st) {
		return
	}
	if latest, newer := c.Check(st); newer {
		fmt.Fprintln(ui.ErrOut)
		fmt.Fprintln(ui.ErrOut, ui.Box("",
			ui.Yellow.Render("New version available! ")+ui.Dim.Render(current)+" → "+ui.Green.Render(latest),
			"Update with: "+ui.Cyan.Render("npm install -g command-shortner"),
		))
	}
}

func maybeTip(st *storage.State) {
	if time.Since(st.LastSuggestTip) < 24*time.Hour {
		return
	}
	if _, err := os.Stat(storage.CommandLog()); err != nil {
		return
	}
	cmds, _ := history.ReadRecent(storage.CommandLog(), 5000)
	existing, names := map[string]bool{}, map[string]bool{}
	for _, e := range app.Get().WS().Entries() {
		existing[e.Alias.Run.Current()] = true
		names[e.Name] = true
	}
	sugs := suggest.Analyze(cmds, existing, names, 5)
	st.LastSuggestTip = time.Now()
	_ = st.Save()
	if len(sugs) > 0 {
		ui.Tip("You typed %q %d times this week. Save it as an alias: boost suggest", ui.Truncate(sugs[0].Command, 60), sugs[0].Count)
	}
}
