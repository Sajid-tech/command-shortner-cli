package shared

import (
	"errors"
	"fmt"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/engine"
	"github.com/Sajid-tech/command-shortner-cli/fuzzy"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

type ExitError struct{ Code int }

func (e ExitError) Error() string { return fmt.Sprintf("exit %d", e.Code) }

func ExitWith(code int) error {
	if code == 0 {
		return nil
	}
	return ExitError{Code: code}
}

func DescribeRunError(err error) error {
	var ge engine.GuardError
	if errors.As(err, &ge) {
		ui.Error("Blocked: %s cannot run right now", ge.Name)
		for _, f := range ge.Failed {
			fmt.Fprintln(ui.ErrOut, ui.Red.Render("  ✖ "+f.Name+": ")+f.Detail)
		}
		return ExitWith(1)
	}
	if errors.Is(err, engine.ErrCancelled) || errors.Is(err, ui.ErrAborted) {
		ui.Warn("Cancelled")
		return ExitWith(130)
	}
	return err
}

func NotFound(name string) error {
	r := app.Get().Runner()
	candidates := append([]string{}, app.Get().WS().Names()...)
	for _, t := range r.Tasks() {
		candidates = append(candidates, t.Name)
	}
	cmdBest, cmdDist, cmdOK := fuzzy.Match(name, SubcommandNames())
	aliasBest, aliasDist, aliasOK := fuzzy.Match(name, candidates)
	switch {
	case cmdOK && (!aliasOK || cmdDist <= aliasDist):
		ui.Error("Unknown command %q. Did you mean \"boost %s\"?", name, cmdBest)
	case aliasOK:
		ui.Error("No alias named %q. Did you mean \"boost %s\"?", name, aliasBest)
	default:
		ui.Error("No alias, task or command named %q.", name)
		fmt.Fprintln(ui.ErrOut, ui.Dim.Render("  See your aliases with \"boost list\", or add it: boost add "+name+" \"<command>\""))
	}
	return ExitWith(1)
}
