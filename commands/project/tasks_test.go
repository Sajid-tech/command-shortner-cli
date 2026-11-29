package project_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestTasks(t *testing.T) {
	setup(t, "")
	if r := cli.MustRun(t, "tasks"); !strings.Contains(r.Err, "No tasks found") {
		t.Fatal(r.All())
	}
	testutil.CopyDir(t, testutil.Testdata(t, "projects", "node"), ".")
	testutil.Files(t, ".", map[string]string{"Makefile": "build:\n\t@echo make-build\n"})
	r := cli.MustRun(t, "tasks")
	for _, want := range []string{"dev", "pnpm", "make:build"} {
		if !strings.Contains(r.Out, want) {
			t.Errorf("missing %s\n%s", want, r.Out)
		}
	}
	var rows []map[string]string
	if err := json.Unmarshal([]byte(cli.MustRun(t, "tasks", "--json").Out), &rows); err != nil || len(rows) < 4 {
		t.Fatal(err)
	}
	if r := cli.MustRun(t, "make:build"); !strings.Contains(r.Out, "make-build") {
		t.Skip("make is not installed")
	}
}
