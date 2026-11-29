package share_test

import (
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/testutil"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestImportLegacyAndConflicts(t *testing.T) {
	setup(t, "aliases:\n  gs: git status -sb\n")
	r := cli.MustRun(t, "import", testutil.Testdata(t, "legacy", "boost-commands.json"))
	if !strings.Contains(r.Out, "1 new, 0 replaced, 1 skipped") || !strings.Contains(r.Out, "--overwrite") {
		t.Fatal(r.Out)
	}
	ws, _ := config.Load()
	if ws.Global.Aliases["gs"].Run.Default != "git status -sb" || ws.Global.Aliases["dps"] == nil {
		t.Fatal("existing aliases are kept")
	}
	r = cli.MustRun(t, "import", testutil.Testdata(t, "legacy", "boost-commands.json"), "--overwrite")
	if !strings.Contains(r.Out, "0 new, 1 replaced") {
		t.Fatal(r.Out)
	}
}

func TestImportFromShell(t *testing.T) {
	setup(t, "")
	testutil.CopyDir(t, testutil.Testdata(t, "shell-rc"), t.TempDir())
	home := t.TempDir()
	t.Setenv("HOME", home)
	testutil.Files(t, home, map[string]string{".zshrc": testutil.ReadFile(t, testutil.Testdata(t, "shell-rc", "zshrc"))})
	r := cli.MustRun(t, "import", "--from-shell")
	if !strings.Contains(r.Out, "new") {
		t.Fatal(r.Out)
	}
	ws, _ := config.Load()
	if ws.Global.Aliases["ll"] == nil || !ws.Global.Aliases["ll"].HasTag("shell") {
		t.Fatal("shell aliases are imported with a tag")
	}
}

func TestImportErrors(t *testing.T) {
	setup(t, "")
	if r := cli.Run(t, "import"); r.Code == 0 || !strings.Contains(r.Err, "--from-shell") {
		t.Fatal(r.Err)
	}
	if r := cli.Run(t, "import", "nope.json"); r.Code == 0 {
		t.Fatal("missing file")
	}
	t.Setenv("HOME", t.TempDir())
	if r := cli.MustRun(t, "import", "--from-shell"); !strings.Contains(r.Err, "No aliases found") {
		t.Fatal(r.Err)
	}
}
