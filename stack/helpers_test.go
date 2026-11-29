package stack

import (
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/testutil"
)

func newStack(t *testing.T, stackYAML string) *Stack {
	t.Helper()
	testutil.NeedPosix(t)
	testutil.Home(t)
	dir := testutil.Project(t, map[string]string{".boost.yaml": stackYAML})
	ws, err := config.LoadFrom(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(ws)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
