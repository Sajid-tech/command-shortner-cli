package share

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/gistsync"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

type syncPayload struct {
	Aliases map[string]*domain.Alias     `yaml:"aliases,omitempty"`
	Envs    map[string]domain.Profile    `yaml:"envs,omitempty"`
	Hosts   map[string]domain.StringList `yaml:"hosts,omitempty"`
}

func NewSyncCmd() *cobra.Command {
	var push, pull bool
	var gistID string
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Keep your aliases the same on all your computers (private GitHub Gist)",
		Long: `Sync your personal aliases through a private GitHub Gist.

First time:     boost secret set GITHUB_TOKEN   (a token with the "gist" permission)
                boost sync                      (creates the gist)
Other computer: boost sync --gist <id>          (the id is printed after the first sync)`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if push && pull {
				return fmt.Errorf("use either --push or --pull")
			}
			client, err := gistsync.NewClient()
			if err != nil {
				return err
			}
			ws := app.Get().WS()
			st := app.Get().State()
			ctx, cancel := context.WithTimeout(app.Get().Ctx, 60*time.Second)
			defer cancel()
			if gistID != "" {
				ws.Global.Settings.GistID = gistID
				if !push {
					pull = true
				}
			}
			local := syncPayload{Aliases: ws.Global.Aliases, Envs: ws.Global.Envs, Hosts: ws.Global.Hosts}
			localData, err := yaml.Marshal(local)
			if err != nil {
				return err
			}
			id := ws.Global.Settings.GistID
			if id == "" {
				g, err := client.Create(ctx, string(localData))
				if err != nil {
					return err
				}
				ws.Global.Settings.GistID = g.ID
				if err := app.Get().Save(config.ScopeGlobal); err != nil {
					return err
				}
				st.LastSync = time.Now().Add(time.Second)
				_ = st.Save()
				ui.Success("Created a private gist and uploaded %d alias(es)", len(local.Aliases))
				fmt.Fprintln(ui.Out, "  On your other computers run: "+ui.Cyan.Render("boost sync --gist "+g.ID))
				return nil
			}
			gist, remote, err := client.Get(ctx, id)
			if err != nil {
				return err
			}
			info, _ := os.Stat(ws.GlobalPath)
			localChanged := info != nil && info.ModTime().After(st.LastSync)
			remoteChanged := gist.UpdatedAt.After(st.LastSync) && remote != ""
			if remote == "" {
				push = true
			}
			if !push && !pull {
				switch {
				case localChanged && remoteChanged:
					if !ui.IsInteractive() {
						return fmt.Errorf("aliases changed both here and in the gist; choose with --push (keep this computer's) or --pull (keep the gist's)")
					}
					choice, err := ui.Select("Aliases changed both here and on another computer. Which one should win?", []ui.Option{
						{Label: "Keep this computer's aliases (upload)", Value: "push"},
						{Label: "Use the gist's aliases (download)", Value: "pull"},
						{Label: "Cancel", Value: "cancel"},
					}, false)
					if err != nil || choice == "cancel" {
						return shared.DescribeRunError(ui.ErrAborted)
					}
					push, pull = choice == "push", choice == "pull"
				case remoteChanged:
					pull = true
				case localChanged:
					push = true
				default:
					ui.Success("Already in sync")
					return nil
				}
			}
			if pull {
				var incoming syncPayload
				if err := yaml.Unmarshal([]byte(remote), &incoming); err != nil {
					return fmt.Errorf("the gist does not contain valid boost aliases: %w", err)
				}
				ws.Global.Aliases = incoming.Aliases
				if ws.Global.Aliases == nil {
					ws.Global.Aliases = map[string]*domain.Alias{}
				}
				ws.Global.Envs = incoming.Envs
				ws.Global.Hosts = incoming.Hosts
				if err := app.Get().Save(config.ScopeGlobal); err != nil {
					return err
				}
				st.LastSync = time.Now().Add(time.Second)
				_ = st.Save()
				ui.Success("Downloaded %d alias(es) from your gist", len(incoming.Aliases))
				return nil
			}
			if _, err := client.Update(ctx, id, string(localData)); err != nil {
				return err
			}
			st.LastSync = time.Now().Add(time.Second)
			_ = st.Save()
			ui.Success("Uploaded %d alias(es) to your gist", len(local.Aliases))
			return nil
		},
	}
	cmd.Flags().BoolVar(&push, "push", false, "upload this computer's aliases")
	cmd.Flags().BoolVar(&pull, "pull", false, "download the gist's aliases")
	cmd.Flags().StringVar(&gistID, "gist", "", "connect to an existing gist id")
	return cmd
}
