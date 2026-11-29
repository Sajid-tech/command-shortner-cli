package cli

import (
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/commands/root"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

type Result struct {
	Out  string
	Err  string
	Code int
}

func (r Result) All() string { return r.Out + r.Err }

func Run(t *testing.T, args ...string) Result {
	t.Helper()
	out, errOut, restore := ui.Capture()
	defer restore()
	app.Reset("test")
	code := root.ExecuteArgs("test", args)
	return Result{Out: out.String(), Err: errOut.String(), Code: code}
}

func MustRun(t *testing.T, args ...string) Result {
	t.Helper()
	r := Run(t, args...)
	if r.Code != 0 {
		t.Fatalf("boost %v exited %d\nstdout:\n%s\nstderr:\n%s", args, r.Code, r.Out, r.Err)
	}
	return r
}
