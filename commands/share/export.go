package share

import (
	"os"
	"path/filepath"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/transfer"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewExportCmd() *cobra.Command {
	var legacy, project bool
	cmd := &cobra.Command{
		Use:   "export [file]",
		Short: "Save your aliases to a JSON file (default: ./boost-commands.json)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			file := "./boost-commands.json"
			if len(args) == 1 {
				file = args[0]
			}
			var entries []config.Entry
			for _, e := range app.Get().WS().Entries() {
				if project == (e.Scope == config.ScopeProject) {
					entries = append(entries, e)
				}
			}
			var data []byte
			var err error
			if legacy {
				data, err = transfer.ExportLegacy(entries)
			} else {
				data, err = transfer.Export(entries)
			}
			if err != nil {
				return err
			}
			path, _ := filepath.Abs(file)
			if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
				return err
			}
			ui.Success("Exported %d alias(es) to %s", len(entries), path)
			return nil
		},
	}
	cmd.Flags().BoolVar(&legacy, "legacy", false, "use the old v2 format (only simple commands)")
	cmd.Flags().BoolVarP(&project, "project", "p", false, "export the project aliases instead of your personal ones")
	return cmd
}
