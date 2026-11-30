package run_test

import (
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestHas(t *testing.T) {
	setup(t, "aliases:\n  hello: echo hi\n")
	if r := cli.Run(t, "__has", "hello"); r.Code != 0 || r.Out != "" || r.Err != "" {
		t.Fatalf("existing alias: %+v", r)
	}
	if r := cli.Run(t, "__has", "nope"); r.Code != 1 || r.Out != "" || r.Err != "" {
		t.Fatalf("missing alias must fail silently: %+v", r)
	}
	testutil.Project(t, map[string]string{".boost.yaml": "aliases:\n  dev: echo dev\n", "Makefile": "build:\n\techo\n"})
	if r := cli.Run(t, "__has", "dev"); r.Code != 0 {
		t.Fatal("project aliases count")
	}
	if r := cli.Run(t, "__has", "build"); r.Code != 1 {
		t.Fatal("tasks are not run by typing their name directly")
	}
}

func TestDirectRun(t *testing.T) {
	setup(t, "aliases:\n  greet: echo hi {{name=you}}\n  list: echo my list\n")
	if r := cli.MustRun(t, "__run", "greet", "name=Sam", "-s"); !strings.Contains(r.Out, "hi Sam -s") {
		t.Fatal("short flags go to the command, like boost <alias>: " + r.All())
	}
	if r := cli.MustRun(t, "__run", "list"); !strings.Contains(r.Out, "my list") {
		t.Fatal("aliases named like boost commands still run their own command")
	}
	if r := cli.Run(t, "__run", "nope"); r.Code != 1 {
		t.Fatal("missing alias")
	}
}

func TestHiddenFromHelp(t *testing.T) {
	setup(t, "")
	if r := cli.MustRun(t, "--help"); strings.Contains(r.Out, "__has") || strings.Contains(r.Out, "__run") {
		t.Fatal(r.Out)
	}
}

func TestFunctionsForOldBash(t *testing.T) {
	setup(t, "aliases:\n  deploy: echo shipping\n  git-update: git pull\n  \"bad name\": echo x\n")
	r := cli.MustRun(t, "__functions", "bash")
	for _, want := range []string{"deploy() { command boost __run deploy", "git-update() {"} {
		if !strings.Contains(r.Out, want) {
			t.Fatalf("missing %q in %s", want, r.Out)
		}
	}
	if strings.Contains(r.Out, "bad name") {
		t.Fatal("names that are not valid functions are skipped")
	}
	if r := cli.Run(t, "__functions", "zsh"); r.Code == 0 {
		t.Fatal("only bash needs functions")
	}
}
