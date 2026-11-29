package insights_test

import (
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestStats(t *testing.T) {
	setup(t, "aliases:\n  long: echo this is a pretty long command to type\n  unused: echo never\n")
	if r := cli.MustRun(t, "stats"); !strings.Contains(r.Out, "No usage yet") {
		t.Fatal(r.Out)
	}
	cli.MustRun(t, "long")
	cli.MustRun(t, "long")
	r := cli.MustRun(t, "stats")
	for _, want := range []string{"long", "2", "saved you", "keystrokes", "Never used: unused", "boost clean"} {
		if !strings.Contains(r.Out, want) {
			t.Errorf("missing %q in\n%s", want, r.Out)
		}
	}
	cli.MustRun(t, "remove", "long")
	if r := cli.MustRun(t, "stats"); !strings.Contains(r.Out, "deleted or from another project") {
		t.Fatal(r.Out)
	}
}
