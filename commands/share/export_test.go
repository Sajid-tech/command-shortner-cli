package share_test

import (
	"os"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestExport(t *testing.T) {
	setup(t, "aliases:\n  gs: git status\n  deploy: {run: ./d.sh, desc: Ship}\n")
	r := cli.MustRun(t, "export")
	if !strings.Contains(r.Out, "Exported 2 alias(es)") {
		t.Fatal(r.Out)
	}
	data, _ := os.ReadFile("boost-commands.json")
	if !strings.Contains(string(data), `"version": 3`) || !strings.Contains(string(data), `"desc": "Ship"`) {
		t.Fatal(string(data))
	}
	cli.MustRun(t, "export", "old.json", "--legacy")
	if got := testutil.ReadFile(t, "old.json"); !strings.Contains(got, `"gs": "git status"`) || strings.Contains(got, "version") {
		t.Fatal(got)
	}
}

func TestExportProject(t *testing.T) {
	setup(t, "aliases:\n  mine: echo\n")
	testutil.Project(t, map[string]string{".boost.yaml": "aliases:\n  team: echo team\n"})
	cli.MustRun(t, "export", "team.json", "--project")
	if got := testutil.ReadFile(t, "team.json"); !strings.Contains(got, "team") || strings.Contains(got, "mine") {
		t.Fatal(got)
	}
}
