package config

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/testutil"
)

func TestSaveAndReload(t *testing.T) {
	testutil.Home(t)
	ws, _ := LoadFrom(t.TempDir())
	ws.Global.Aliases["gs"] = domain.NewAlias("git status")
	ws.Global.Aliases["deploy"] = &domain.Alias{Run: domain.RunSpec{Default: "./d.sh"}, Desc: "Deploy"}
	if err := ws.Save(ScopeGlobal); err != nil {
		t.Fatal(err)
	}
	text := testutil.ReadFile(t, ws.GlobalPath)
	if !strings.Contains(text, "gs: git status\n") || !strings.Contains(text, "desc: Deploy") {
		t.Fatalf("unexpected file:\n%s", text)
	}
	again, _ := LoadFrom(t.TempDir())
	if again.Global.Aliases["deploy"].Desc != "Deploy" {
		t.Fatal("reload")
	}
}

func TestSaveProjectWithoutFileFails(t *testing.T) {
	testutil.Home(t)
	ws, _ := LoadFrom(t.TempDir())
	if err := ws.Save(ScopeProject); err == nil || !strings.Contains(err.Error(), "boost init") {
		t.Fatalf("got %v", err)
	}
}

func TestMarshalEmpty(t *testing.T) {
	out, err := Marshal(&File{})
	if err != nil || string(out) != "aliases: {}\n" {
		t.Fatalf("%q %v", out, err)
	}
}

func TestWriteFileCreatesFolders(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a", "b", "c.yaml")
	if err := WriteFile(p, &File{Aliases: map[string]*domain.Alias{"x": domain.NewAlias("y")}}); err != nil {
		t.Fatal(err)
	}
	if testutil.ReadFile(t, p) != "aliases:\n  x: \"y\"\n" {
		t.Fatalf("%q", testutil.ReadFile(t, p))
	}
}
