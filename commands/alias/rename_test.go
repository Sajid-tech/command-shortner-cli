package alias_test

import (
	"strings"
	"testing"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestRenameKeepsStats(t *testing.T) {
	setup(t, "aliases:\n  gs: git status\n  taken: x\n")
	st := storage.LoadState()
	st.RecordRun("gs", time.Second)
	st.Save()
	cli.MustRun(t, "rename", "gs", "st")
	ws := load(t)
	if ws.Global.Aliases["st"] == nil || ws.Global.Aliases["gs"] != nil {
		t.Fatal("rename")
	}
	if storage.LoadState().Stat("st").Runs != 1 {
		t.Fatal("stats move with the alias")
	}
	for args, want := range map[string]string{"st taken": "already exists", "ghost x": "No alias", "st bad:name": "can only use"} {
		r := cli.Run(t, append([]string{"mv"}, strings.Fields(args)...)...)
		if r.Code == 0 || !strings.Contains(r.Err, want) {
			t.Errorf("%s: %s", args, r.Err)
		}
	}
}
