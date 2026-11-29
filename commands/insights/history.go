package insights

import (
	"fmt"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewHistoryCmd() *cobra.Command {
	var limit int
	var failedOnly bool
	cmd := &cobra.Command{
		Use:   "history [alias]",
		Short: "Show recent runs with their result and time",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			entries, err := storage.ReadHistory()
			if err != nil {
				return err
			}
			var rows [][]string
			for i := len(entries) - 1; i >= 0 && len(rows) < limit; i-- {
				e := entries[i]
				if e.Kind == "shell" {
					continue
				}
				if len(args) == 1 && e.Name != args[0] {
					continue
				}
				if failedOnly && e.ExitCode == 0 {
					continue
				}
				status := ui.Green.Render("✔")
				if e.ExitCode != 0 {
					status = ui.Red.Render(fmt.Sprintf("✖ %d", e.ExitCode))
				}
				extra := ""
				if e.Env != "" {
					extra += " env:" + e.Env
				}
				if len(e.Hosts) > 0 {
					extra += " @" + strings.Join(e.Hosts, ",@")
				}
				rows = append(rows, []string{e.Name, status, ui.FormatDuration(e.Duration()), ui.Ago(e.Time), ui.Truncate(e.Command+extra, 50)})
			}
			if len(rows) == 0 {
				fmt.Fprintln(ui.Out, ui.Yellow.Render("No runs yet."))
				return nil
			}
			fmt.Fprintln(ui.Out, ui.Table([]string{"Name", "Result", "Took", "When", "Command"}, rows))
			fmt.Fprintln(ui.Out, ui.Dim.Render("  Run the last one again: boost again · see saved output: boost logs <name>"))
			return nil
		},
	}
	cmd.Flags().IntVarP(&limit, "number", "n", 20, "how many runs to show")
	cmd.Flags().BoolVar(&failedOnly, "failed", false, "only failed runs")
	return cmd
}
