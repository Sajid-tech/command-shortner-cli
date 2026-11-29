package engine

import (
	"bytes"
	"context"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/testutil"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

func newRunner(t *testing.T, yamlText string) *Runner {
	t.Helper()
	testutil.NeedPosix(t)
	home := testutil.Home(t)
	t.Setenv("BOOST_NO_PROJECT", "1")
	testutil.WriteConfig(t, home, yamlText)
	ws, err := config.LoadFrom(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r := New(ws, storage.LoadState())
	r.Interactive = func() bool { return false }
	return r
}

func run(t *testing.T, r *Runner, name string, req Request) (int, string, error) {
	t.Helper()
	tg, err := r.Resolve(name)
	if err != nil {
		t.Fatal(err)
	}
	return runTarget(t, r, tg, req)
}

func runTarget(t *testing.T, r *Runner, tg Target, req Request) (int, string, error) {
	t.Helper()
	buf := &bytes.Buffer{}
	req.Stdout, req.Stderr = buf, buf
	_, errOut, restore := ui.Capture()
	defer restore()
	res, err := r.Run(context.Background(), tg, req)
	return res.ExitCode, buf.String() + errOut.String(), err
}
