package alias_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestListEmptyAndFull(t *testing.T) {
	setup(t, "")
	if r := cli.MustRun(t, "list"); !strings.Contains(r.Out, "No aliases saved yet") {
		t.Fatal(r.Out)
	}
	setup(t, "aliases:\n  gs: git status\n  deploy:\n    run: ./d.sh\n    desc: Ship it\n    tags: ops\n")
	testutil.Project(t, map[string]string{".boost.yaml": "aliases:\n  dev: npm run dev\n", "Makefile": "build:\n\techo\n"})
	r := cli.MustRun(t, "list")
	for _, want := range []string{"Project aliases", "dev", "Your aliases", "gs", "git status", "Ship it", "#ops", "1 project task(s)"} {
		if !strings.Contains(r.Out, want) {
			t.Errorf("missing %q in\n%s", want, r.Out)
		}
	}
}

func TestListFilters(t *testing.T) {
	setup(t, "aliases:\n  a: {run: x, tags: ops}\n  b: y\n")
	if r := cli.MustRun(t, "list", "--tag", "ops"); strings.Contains(r.Out, " b ") || !strings.Contains(r.Out, " a ") {
		t.Fatal(r.Out)
	}
	var rows []map[string]any
	r := cli.MustRun(t, "list", "--json")
	if err := json.Unmarshal([]byte(r.Out), &rows); err != nil || len(rows) != 2 || rows[0]["scope"] != "global" {
		t.Fatal(r.Out, err)
	}
	if r := cli.MustRun(t, "ls", "--tag", "nothing"); !strings.Contains(r.Err, "No aliases with tag") {
		t.Fatal(r.Err)
	}
}
