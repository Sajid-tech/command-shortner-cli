package alias

import (
	"fmt"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/shared"
	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/placeholder"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewAddCmd() *cobra.Command {
	var o struct {
		desc, linux, mac, windows, chain, cwd, confirm, branch string
		tags, env, tools                                       []string
		project, global, force, log, agent, cont, clean        bool
		retry                                                  int
	}
	cmd := &cobra.Command{
		Use:   "add <alias> [command]",
		Short: "Save a command under a short alias",
		Example: `  boost add gs "git status"
  boost add gc 'git commit -m "{{message}}"'
  boost add deploy "./deploy.sh" --desc "Deploy the app" --tag ops --confirm "Deploy now?"
  boost add ip --linux "ip a" --mac "ifconfig" --windows "ipconfig"
  boost add release --chain "lint+test,build,deploy"
  boost add api "npm start" --cwd ~/projects/api --env PORT=4000
  boost add dev "npm run dev" --project`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			if err := domain.ValidateName(name); err != nil {
				return err
			}
			command := strings.Join(args[1:], " ")
			if command == "" && o.linux == "" && o.mac == "" && o.windows == "" && o.chain == "" {
				if !ui.IsInteractive() {
					return fmt.Errorf("missing command. Example: boost add %s \"git status\"", name)
				}
				v, err := ui.Input("Command for "+name, "e.g. git status", "")
				if err != nil {
					return shared.DescribeRunError(err)
				}
				command = strings.TrimSpace(v)
				if command == "" {
					return fmt.Errorf("command cannot be empty")
				}
			}
			scope, err := shared.ScopeFromFlags(o.project, o.global)
			if err != nil {
				return err
			}
			ws := app.Get().WS()
			name, err = shared.ChooseName(name, func(n string) bool { _, ok := ws.LookupIn(n, scope); return ok })
			if err != nil {
				return err
			}
			if _, exists := ws.LookupIn(name, scope); exists && !o.force {
				return fmt.Errorf("alias %q already exists. Change it with \"boost edit %s\", or replace it with --force", name, name)
			}
			env, err := shared.ParseEnvPairs(o.env)
			if err != nil {
				return err
			}
			a := &domain.Alias{
				Run:             domain.RunSpec{Default: command, Linux: o.linux, Darwin: o.mac, Windows: o.windows},
				Desc:            o.desc,
				Tags:            o.tags,
				Cwd:             o.cwd,
				Env:             env,
				Confirm:         domain.Confirm(o.confirm),
				Steps:           domain.ParseChain(o.chain),
				Retry:           o.retry,
				ContinueOnError: o.cont,
				Log:             o.log,
				Agent:           o.agent,
			}
			if o.branch != "" || o.clean || len(o.tools) > 0 {
				a.Require = &domain.Require{Branch: o.branch, CleanGit: o.clean, Tools: o.tools}
			}
			f, _ := ws.File(scope)
			f.Aliases[name] = a
			if err := app.Get().Save(scope); err != nil {
				return err
			}
			st := app.Get().State()
			st.MarkCreated(name)
			_ = st.Save()
			ui.Success("Saved %s alias %q → %s", scope.Label(), name, a.Summary())
			if vars := placeholder.Vars(a.Run.Current()); len(vars) > 0 {
				var names []string
				for _, v := range vars {
					names = append(names, v.Name+"=...")
				}
				fmt.Fprintln(ui.Out, ui.Dim.Render("  boost will ask for values when you run it, or pass them: boost "+name+" "+strings.Join(names, " ")))
			}
			if shared.IsSubcommand(name) {
				ui.Warn("%q is also a boost command, so run this alias with: boost run %s", name, name)
			}
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVarP(&o.desc, "desc", "d", "", "short description")
	f.StringSliceVarP(&o.tags, "tag", "t", nil, "tag (repeat or comma-separate)")
	f.StringVar(&o.linux, "linux", "", "command to use on Linux")
	f.StringVar(&o.mac, "mac", "", "command to use on macOS")
	f.StringVar(&o.windows, "windows", "", "command to use on Windows")
	f.StringVar(&o.chain, "chain", "", "make a workflow from other aliases, e.g. \"lint+test,build,deploy\" (+ runs in parallel)")
	f.StringVar(&o.cwd, "cwd", "", "folder to run the command in")
	f.StringArrayVar(&o.env, "env", nil, "environment variable KEY=VALUE (repeatable)")
	f.StringVar(&o.confirm, "confirm", "", "ask this question before running (\"true\" for a default question)")
	f.StringVar(&o.branch, "require-branch", "", "only run on this git branch")
	f.BoolVar(&o.clean, "require-clean", false, "only run when git has no uncommitted changes")
	f.StringSliceVar(&o.tools, "require-tool", nil, "only run when these tools are installed")
	f.IntVar(&o.retry, "retry", 0, "retry failed workflow steps this many times")
	f.BoolVar(&o.cont, "continue-on-error", false, "keep running the workflow when a step fails")
	f.BoolVar(&o.log, "log", false, "save the output of every run (see it with boost logs)")
	f.BoolVar(&o.agent, "agent", false, "allow AI agents to run this alias through boost mcp")
	f.BoolVarP(&o.project, "project", "p", false, "save to this project's .boost.yaml")
	f.BoolVarP(&o.global, "global", "g", false, "save to your personal aliases (default)")
	f.BoolVarP(&o.force, "force", "f", false, "replace the alias if it already exists")
	return cmd
}
