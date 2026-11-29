package alias

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/platform"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

func NewEditCmd() *cobra.Command {
	var run, desc string
	var tags []string
	var project, global bool
	cmd := &cobra.Command{
		Use:               "edit <alias>",
		Short:             "Change an alias (opens your editor, or use flags)",
		Example:           "  boost edit gs\n  boost edit gs --run \"git status -sb\"\n  boost edit deploy --desc \"Deploy to production\" --tag ops",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: shared.CompleteAliases,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			ws := app.Get().WS()
			scope := config.Scope("")
			switch {
			case project:
				scope = config.ScopeProject
			case global:
				scope = config.ScopeGlobal
			default:
				if _, s, ok := ws.Lookup(name); ok {
					scope = s
				}
			}
			a, ok := ws.LookupIn(name, scope)
			if !ok {
				return shared.NotFound(name)
			}
			f, _ := ws.File(scope)
			flagsUsed := cmd.Flags().Changed("run") || cmd.Flags().Changed("desc") || cmd.Flags().Changed("tag")
			switch {
			case flagsUsed:
				if cmd.Flags().Changed("run") {
					a.Run.Default = run
				}
				if cmd.Flags().Changed("desc") {
					a.Desc = desc
				}
				if cmd.Flags().Changed("tag") {
					a.Tags = tags
				}
			case !ui.IsInteractive():
				return fmt.Errorf("use --run, --desc or --tag to edit without a terminal")
			default:
				editor := platform.Editor(ws.Settings().Editor)
				if editor == "" || a.IsSimple() {
					v, err := ui.Input("Command for "+name, "", a.Run.Default)
					if err != nil {
						return shared.DescribeRunError(err)
					}
					if strings.TrimSpace(v) == "" {
						return fmt.Errorf("command cannot be empty")
					}
					a.Run.Default = strings.TrimSpace(v)
					break
				}
				edited, err := editInEditor(editor, name, a)
				if err != nil {
					return err
				}
				f.Aliases[name] = edited
				a = edited
			}
			if err := app.Get().Save(scope); err != nil {
				return err
			}
			ui.Success("Updated %q → %s", name, a.Summary())
			return nil
		},
	}
	cmd.Flags().StringVar(&run, "run", "", "new command")
	cmd.Flags().StringVarP(&desc, "desc", "d", "", "new description")
	cmd.Flags().StringSliceVarP(&tags, "tag", "t", nil, "replace tags")
	cmd.Flags().BoolVarP(&project, "project", "p", false, "edit the project alias")
	cmd.Flags().BoolVarP(&global, "global", "g", false, "edit your personal alias")
	return cmd
}

func editInEditor(editor, name string, a *domain.Alias) (*domain.Alias, error) {
	type full domain.Alias
	data, err := yaml.Marshal(map[string]any{name: full(*a)})
	if err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp("", "boost-"+name+"-*.yaml")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	tmp.Write(data)
	tmp.Close()
	for {
		parts := strings.Fields(editor)
		c := exec.Command(parts[0], append(parts[1:], tmp.Name())...)
		c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
		if err := c.Run(); err != nil {
			return nil, fmt.Errorf("editor failed: %w", err)
		}
		edited, _ := os.ReadFile(tmp.Name())
		var parsed map[string]*domain.Alias
		err := yaml.Unmarshal(edited, &parsed)
		if err == nil {
			if v, ok := parsed[name]; ok && v != nil && (!v.Run.IsZero() || v.IsWorkflow()) {
				return v, nil
			}
			err = fmt.Errorf("the file must keep the %q key and a run command", name)
		}
		ui.Error("%v", err)
		again, cerr := ui.Confirm("Open the editor again?", true)
		if cerr != nil || !again {
			return nil, fmt.Errorf("nothing changed")
		}
	}
}
