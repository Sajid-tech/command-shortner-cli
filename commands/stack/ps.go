package stack

import (
	"fmt"
	"strconv"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/stack"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewPsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ps",
		Short: "Show which stack services are running",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := stack.New(app.Get().WS())
			if err != nil {
				return err
			}
			var rows [][]string
			for _, st := range s.Status() {
				status := ui.Dim.Render("stopped")
				pid, uptime := "", ""
				if st.Running {
					status = ui.Green.Render("running")
					pid = strconv.Itoa(st.PID)
					uptime = ui.FormatDuration(st.Uptime)
				}
				port := ""
				if st.Port > 0 {
					port = strconv.Itoa(st.Port)
				}
				rows = append(rows, []string{st.Name, status, pid, port, uptime})
			}
			fmt.Fprintln(ui.Out, ui.Table([]string{"Service", "Status", "PID", "Port", "Up for"}, rows))
			return nil
		},
	}
}
