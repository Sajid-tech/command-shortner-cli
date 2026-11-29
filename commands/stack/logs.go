package stack

import (
	"fmt"
	"os"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/stack"
	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewLogsCmd() *cobra.Command {
	var follow bool
	cmd := &cobra.Command{
		Use:   "logs <service|alias>",
		Short: "Show the output of a stack service, or the last saved run of an alias",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			if s, err := stack.New(app.Get().WS()); err == nil {
				if _, ok := s.Services[name]; ok && s.HasLog(name) {
					return s.Logs(app.Get().Ctx, name, follow, ui.Out)
				}
			}
			entries, _ := storage.ReadHistory()
			for i := len(entries) - 1; i >= 0; i-- {
				e := entries[i]
				if e.Name == name && e.LogFile != "" {
					data, err := os.ReadFile(e.LogFile)
					if err != nil {
						continue
					}
					fmt.Fprintln(ui.ErrOut, ui.Dim.Render(fmt.Sprintf("%s · %s · exit %d", e.Time.Format("2006-01-02 15:04"), ui.FormatDuration(e.Duration()), e.ExitCode)))
					ui.Out.Write(data)
					return nil
				}
			}
			return fmt.Errorf("no saved output for %q. Save it next time with: boost %s --log (or add \"log: true\" to the alias)", name, name)
		},
	}
	cmd.Flags().BoolVarP(&follow, "follow", "f", false, "keep showing new output (stack services)")
	return cmd
}
