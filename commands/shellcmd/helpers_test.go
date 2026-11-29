package shellcmd_test

import (
	"testing"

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
