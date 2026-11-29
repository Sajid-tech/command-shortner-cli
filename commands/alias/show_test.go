package alias_test

import (
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestShowAlias(t *testing.T) {
	setup(t, `aliases:
  deploy:
    run:
      default: ./d.sh {{target=staging}} {{secret:TOKEN}}
      windows: d.cmd
    desc: Ship it
    tags: [ops]
    env: {A: "1"}
    confirm: true
    require: {branch: main}
    log: true
    agent: true
`)
	r := cli.MustRun(t, "show", "deploy")
	for _, want := range []string{"Ship it", "run (default)", "run (windows)", "ops", "A=1", "branch main", "target (default staging)", "TOKEN", "logging", "allowed", "never"} {
		if !strings.Contains(r.Out, want) {
			t.Errorf("missing %q in\n%s", want, r.Out)
		}
	}
}

func TestShowTaskAndMissing(t *testing.T) {
	setup(t, "")
	testutil.Project(t, map[string]string{"Makefile": "# Build it\nbuild:\n\techo\n"})
	if r := cli.MustRun(t, "show", "build"); !strings.Contains(r.Out, "project task (make)") || !strings.Contains(r.Out, "Build it") {
		t.Fatal(r.Out)
	}
	if r := cli.Run(t, "show", "nope"); r.Code != 1 {
		t.Fatal("missing")
	}
}
