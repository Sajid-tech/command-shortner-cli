package root_test

import (
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/commands/root"
	"github.com/Sajid-tech/command-shortner-cli/testutil"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestVersionAndHelp(t *testing.T) {
	testutil.Home(t)
	if r := cli.MustRun(t, "--version"); r.Out != "boost test\n" {
		t.Fatalf("%q", r.Out)
	}
	r := cli.MustRun(t)
	if !strings.Contains(r.Out, "Quick start") || !strings.Contains(r.Out, "Available Commands") {
		t.Fatal("no args shows welcome and help without a terminal:\n" + r.Out)
	}
}

func TestShortcutAndTypos(t *testing.T) {
	testutil.NeedPosix(t)
	home := testutil.Home(t)
	testutil.WriteConfig(t, home, "aliases:\n  hello: echo hello there\n  lint: echo lint\n")
	if r := cli.MustRun(t, "hello"); !strings.Contains(r.All(), "hello there") {
		t.Fatal(r.All())
	}
	r := cli.Run(t, "helo")
	if r.Code != 1 || !strings.Contains(r.Err, `Did you mean "boost hello"`) {
		t.Fatal(r.Err)
	}
	r = cli.Run(t, "lst")
	if r.Code != 1 || !strings.Contains(r.Err, `Did you mean "boost list"`) {
		t.Fatal("boost commands win ties: " + r.Err)
	}
	if r := cli.Run(t, "zzzzzz"); !strings.Contains(r.Err, "No alias, task or command") {
		t.Fatal(r.Err)
	}
}

func TestExitCodesPassThrough(t *testing.T) {
	testutil.NeedPosix(t)
	home := testutil.Home(t)
	testutil.WriteConfig(t, home, "aliases:\n  boom: exit 42\n")
	if r := cli.Run(t, "boom"); r.Code != 42 {
		t.Fatal(r.Code)
	}
}

func TestIsShortcut(t *testing.T) {
	cmd := root.New("x")
	cases := map[string]bool{"gs": true, "list": false, "ls": false, "--help": false, "help": false, "completion": false}
	for arg, want := range cases {
		if got := root.IsShortcut(cmd, []string{arg}); got != want {
			t.Errorf("%s: %v", arg, got)
		}
	}
	if root.IsShortcut(cmd, nil) {
		t.Fatal("no args")
	}
}

func TestEveryCommandHasHelp(t *testing.T) {
	cmd := root.New("x")
	if len(cmd.Commands()) < 35 {
		t.Fatalf("only %d commands registered", len(cmd.Commands()))
	}
	for _, c := range cmd.Commands() {
		if !c.Hidden && c.Short == "" {
			t.Errorf("%s has no description", c.Name())
		}
	}
}
