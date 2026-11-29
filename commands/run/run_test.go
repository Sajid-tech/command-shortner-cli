package run_test

import (
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestRunWithShortFlags(t *testing.T) {
	setup(t, "aliases:\n  greet: echo hi {{name}}\n")
	r := cli.MustRun(t, "run", "greet", "name=Sam", "-s")
	if !strings.Contains(r.Out, "hi Sam") || strings.Contains(r.Err, "Running") {
		t.Fatal(r.All())
	}
	r = cli.MustRun(t, "run", "greet", "name=X", "-n")
	if !strings.Contains(r.Out, "Would run: echo hi X") {
		t.Fatal(r.Out)
	}
	r = cli.MustRun(t, "run", "greet", "name=Y", "--", "-s")
	if !strings.Contains(r.Out, "hi Y -s") {
		t.Fatal("after -- everything goes to the command: " + r.Out)
	}
}

func TestRunHelpAndMissing(t *testing.T) {
	setup(t, "")
	if r := cli.MustRun(t, "run", "--help"); !strings.Contains(r.Out, "@host") {
		t.Fatal(r.Out)
	}
	if r := cli.Run(t, "run", "nope"); r.Code != 1 {
		t.Fatal("missing alias")
	}
	if r := cli.Run(t, "run"); r.Code == 0 || !strings.Contains(r.Err, "interactive terminal") {
		t.Fatal("picker needs a terminal: " + r.Err)
	}
}

func TestRunReservedNameAlias(t *testing.T) {
	setup(t, "aliases:\n  list: echo my own list\n")
	if r := cli.MustRun(t, "run", "list"); !strings.Contains(r.Out, "my own list") {
		t.Fatal(r.Out)
	}
}
