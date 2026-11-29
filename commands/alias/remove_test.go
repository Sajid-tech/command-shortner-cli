package alias_test

import (
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestRemoveMovesToTrash(t *testing.T) {
	setup(t, "aliases:\n  a: echo a\n  b: echo b\n  c: echo c\n")
	r := cli.MustRun(t, "remove", "a", "b")
	if !strings.Contains(r.Out, "boost undo") {
		t.Fatal(r.Out)
	}
	ws := load(t)
	if len(ws.Global.Aliases) != 1 {
		t.Fatal("remove")
	}
	if len(storage.LoadState().Trash) != 2 {
		t.Fatal("trash")
	}
}

func TestRemoveMissing(t *testing.T) {
	setup(t, "aliases:\n  a: echo a\n")
	r := cli.Run(t, "rm", "a", "ghost")
	if r.Code != 1 || !strings.Contains(r.Err, `"ghost" not found`) {
		t.Fatal(r.Err)
	}
	if len(load(t).Global.Aliases) != 0 {
		t.Fatal("found aliases are still removed")
	}
}
