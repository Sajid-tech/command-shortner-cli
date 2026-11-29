package alias_test

import (
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/testutil"
)

func setup(t *testing.T, yamlText string) string {
	t.Helper()
	testutil.NeedPosix(t)
	home := testutil.Home(t)
	t.Chdir(t.TempDir())
	if yamlText != "" {
		testutil.WriteConfig(t, home, yamlText)
	}
	return home
}

func load(t *testing.T) *config.Workspace {
	t.Helper()
	ws, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	return ws
}
