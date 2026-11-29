package project_test

import (
	"os"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestInit(t *testing.T) {
	setup(t, "")
	cli.MustRun(t, "init")
	data, _ := os.ReadFile(".boost.yaml")
	if !strings.Contains(string(data), "hello:") {
		t.Fatal(string(data))
	}
	if r := cli.MustRun(t, "hello", "name=Sam"); !strings.Contains(r.Out, "Hello, Sam!") {
		t.Fatal(r.Out)
	}
	if r := cli.Run(t, "init"); r.Code == 0 || !strings.Contains(r.Err, "already exists") {
		t.Fatal(r.Err)
	}
}

func TestInitAllowsTestTasksForAgents(t *testing.T) {
	setup(t, "")
	testutil.Project(t, map[string]string{"Makefile": "test:\n\techo\nlint:\n\techo\nclean:\n\techo\n"})
	cli.MustRun(t, "init")
	data, _ := os.ReadFile(".boost.yaml")
	if !strings.Contains(string(data), "- test") || !strings.Contains(string(data), "- lint") || strings.Contains(string(data), "- clean") {
		t.Fatal(string(data))
	}
}
