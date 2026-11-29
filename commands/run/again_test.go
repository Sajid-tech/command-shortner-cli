package run_test

import (
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestAgain(t *testing.T) {
	setup(t, "aliases:\n  greet: echo hello {{name}}\n")
	if r := cli.Run(t, "again"); r.Code == 0 || !strings.Contains(r.Err, "nothing has been run") {
		t.Fatal(r.Err)
	}
	cli.MustRun(t, "greet", "name=Ann", "extra")
	r := cli.MustRun(t, "again")
	if !strings.Contains(r.Err, "again: greet extra") || !strings.Contains(r.Out, "hello Ann extra") {
		t.Fatal(r.All())
	}
}
