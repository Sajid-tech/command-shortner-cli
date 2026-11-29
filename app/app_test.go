package app

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/testutil"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

func TestLazyLoadingAndReload(t *testing.T) {
	home := testutil.Home(t)
	testutil.WriteConfig(t, home, "aliases:\n  gs: git status\n")
	a := Reset("1.2.3")
	if a.Loaded() || Get() != a || a.Version != "1.2.3" {
		t.Fatal("reset")
	}
	if a.WS().Global.Aliases["gs"] == nil || !a.Loaded() {
		t.Fatal("load")
	}
	r := a.Runner()
	if r != a.Runner() || r.Out != ui.Out {
		t.Fatal("runner is cached and uses ui writers")
	}
	testutil.WriteConfig(t, home, "aliases:\n  new: echo\n")
	a.Reload()
	if a.WS().Global.Aliases["new"] == nil || a.Runner() == r {
		t.Fatal("reload")
	}
}

func TestBadConfigExits(t *testing.T) {
	home := testutil.Home(t)
	testutil.WriteConfig(t, home, "aliases: [broken")
	code := 0
	exit = func(c int) { code = c }
	defer func() { exit = os.Exit }()
	_, errOut, restore := ui.Capture()
	Reset("x").WS()
	restore()
	if code != 1 || !strings.Contains(errOut.String(), "Could not read your boost config") {
		t.Fatal(code, errOut.String())
	}
}

func TestMigrationWelcome(t *testing.T) {
	testutil.Home(t)
	if runtime.GOOS != "linux" {
		t.Skip("legacy path layout differs")
	}
	legacy := storage.LegacyConfigFiles()[0]
	os.MkdirAll(filepath.Dir(legacy), 0o755)
	os.WriteFile(legacy, []byte(`{"commands":{"gs":"git status"},"stats":{"gs":9}}`), 0o644)
	out, _, restore := ui.Capture()
	a := Reset("3.0.0")
	a.WS()
	restore()
	if !strings.Contains(out.String(), "Imported 1 alias") || a.State().Stat("gs").Runs != 9 || a.State().Stat("gs").Created.IsZero() {
		t.Fatal(out.String())
	}
}
