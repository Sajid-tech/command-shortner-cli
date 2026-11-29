package alias_test

import (
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestUndo(t *testing.T) {
	setup(t, "aliases:\n  a:\n    run: echo a\n    desc: keep me\n  b: echo b\n")
	if r := cli.Run(t, "undo"); r.Code == 0 || !strings.Contains(r.Err, "nothing to undo") {
		t.Fatal(r.Err)
	}
	cli.MustRun(t, "remove", "a")
	cli.MustRun(t, "remove", "b")
	cli.MustRun(t, "undo", "a")
	ws := load(t)
	if ws.Global.Aliases["a"] == nil || ws.Global.Aliases["a"].Desc != "keep me" || ws.Global.Aliases["b"] != nil {
		t.Fatal("undo by name restores everything about the alias")
	}
	cli.MustRun(t, "undo")
	if load(t).Global.Aliases["b"] == nil {
		t.Fatal("undo latest")
	}
	cli.MustRun(t, "remove", "b")
	cli.MustRun(t, "add", "b", "something else")
	if r := cli.Run(t, "undo"); r.Code == 0 || !strings.Contains(r.Err, "already exists") {
		t.Fatal(r.Err)
	}
}
