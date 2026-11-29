package alias_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestEditWithFlags(t *testing.T) {
	setup(t, "aliases:\n  gs: git status\n")
	cli.MustRun(t, "edit", "gs", "--run", "git status -sb", "--desc", "Short status", "--tag", "git")
	a := load(t).Global.Aliases["gs"]
	if a.Run.Default != "git status -sb" || a.Desc != "Short status" || a.Tags[0] != "git" {
		t.Fatalf("%+v", a)
	}
}

func TestEditNeedsFlagsWithoutTerminal(t *testing.T) {
	setup(t, "aliases:\n  gs: git status\n")
	if r := cli.Run(t, "edit", "gs"); r.Code == 0 || !strings.Contains(r.Err, "--run") {
		t.Fatal(r.Err)
	}
	if r := cli.Run(t, "edit", "ghost", "--run", "x"); r.Code != 1 {
		t.Fatal("missing alias")
	}
}

func TestEditProjectScope(t *testing.T) {
	setup(t, "aliases:\n  dev: global dev\n")
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, ".boost.yaml"), []byte("aliases:\n  dev: npm run dev\n"), 0o644)
	t.Chdir(dir)
	cli.MustRun(t, "edit", "dev", "--run", "pnpm dev")
	ws := load(t)
	if ws.Project.Aliases["dev"].Run.Default != "pnpm dev" || ws.Global.Aliases["dev"].Run.Default != "global dev" {
		t.Fatal("edit changes the alias you see (the project one)")
	}
}
