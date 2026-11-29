package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil"
)

func TestLoadWithoutConfigCreatesEmptyWorkspace(t *testing.T) {
	testutil.Home(t)
	ws, err := LoadFrom(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(ws.Global.Aliases) != 0 || ws.Project != nil || ws.Migrated != nil {
		t.Fatalf("%+v", ws)
	}
}

func TestLoadFullFile(t *testing.T) {
	home := testutil.Home(t)
	testutil.WriteConfig(t, home, `
aliases:
  gs: git status
  empty:
envs:
  prod:
    vars: {URL: x}
    confirm: true
stack:
  db: docker compose up db
hosts:
  web: deploy@1.2.3.4
settings:
  shell: /bin/zsh
`)
	ws, err := LoadFrom(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if ws.Global.Aliases["gs"].Run.Default != "git status" {
		t.Fatal("alias")
	}
	if _, ok := ws.Global.Aliases["empty"]; ok {
		t.Fatal("empty aliases should be dropped")
	}
	if ws.Settings().Shell != "/bin/zsh" || ws.Stack()["db"] == nil || ws.Hosts()["web"][0] != "deploy@1.2.3.4" {
		t.Fatal("sections")
	}
}

func TestLoadReportsBadYAML(t *testing.T) {
	home := testutil.Home(t)
	testutil.WriteConfig(t, home, "aliases: [this is: wrong")
	_, err := LoadFrom(t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "config.yaml") {
		t.Fatalf("expected a helpful error, got %v", err)
	}
}

func TestReadFileMissing(t *testing.T) {
	if _, err := ReadFile(filepath.Join(t.TempDir(), "nope.yaml")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
