package insights

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewStatsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stats",
		Short: "See which aliases you use most and how much typing boost saved you",
		RunE: func(cmd *cobra.Command, args []string) error {
			st := app.Get().State()
			ws := app.Get().WS()
			type row struct {
				name string
				s    *storage.AliasStats
			}
			var rows []row
			for name, s := range st.Stats {
				if s.Runs > 0 {
					rows = append(rows, row{name, s})
				}
			}
			if len(rows) == 0 {
				fmt.Fprintln(ui.Out, ui.Yellow.Render("No usage yet. Run some aliases first!"))
				return nil
			}
			sort.Slice(rows, func(i, j int) bool { return rows[i].s.Runs > rows[j].s.Runs })
			var table [][]string
			for _, r := range rows {
				cmdText := ui.Dim.Render("(deleted or from another project)")
				if a, _, ok := ws.Lookup(r.name); ok {
					cmdText = ui.Truncate(a.Summary(), 40)
				} else if strings.Contains(r.name, ":") {
					cmdText = ui.Magenta.Render("task")
				}
				avg := time.Duration(r.s.TotalMs/int64(r.s.Runs)) * time.Millisecond
				table = append(table, []string{r.name, strconv.Itoa(r.s.Runs), ui.Ago(r.s.LastUsed), ui.FormatDuration(avg), cmdText})
			}
			fmt.Fprintln(ui.Out, ui.Accent.Render("📊 Your most used commands"))
			fmt.Fprintln(ui.Out, ui.Table([]string{"Alias", "Runs", "Last used", "Avg time", "Command"}, table))
			total, _ := shared.SavedChars()
			if total > 0 {
				saved := time.Duration(float64(total)/shared.CharsPerSecond) * time.Second
				fmt.Fprintln(ui.Out, ui.Green.Render(fmt.Sprintf("⏱  boost saved you ~%s and %s keystrokes", ui.FormatDuration(saved), humanInt(total))))
			}
			var never []string
			for _, e := range ws.Entries() {
				if st.Stat(e.Name).Runs == 0 {
					never = append(never, e.Name)
				}
			}
			if len(never) > 0 {
				fmt.Fprintln(ui.Out, ui.Dim.Render("Never used: "+strings.Join(never, ", ")))
				fmt.Fprintln(ui.Out, ui.Dim.Render("Clean up old aliases with: boost clean"))
			}
			return nil
		},
	}
}

func humanInt(n int64) string {
	s := strconv.FormatInt(n, 10)
	var out []byte
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, c)
	}
	return string(out)
}
