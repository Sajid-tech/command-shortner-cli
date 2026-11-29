package insights_test

import (
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestHistory(t *testing.T) {
	setup(t, "aliases:\n  ok: echo fine\n  bad: exit 5\nenvs:\n  qa: {}\n")
	if r := cli.MustRun(t, "history"); !strings.Contains(r.Out, "No runs yet") {
		t.Fatal(r.Out)
	}
	cli.MustRun(t, "ok", "--env", "qa")
	cli.Run(t, "bad")
	r := cli.MustRun(t, "history")
	if !strings.Contains(r.Out, "✖ 5") || !strings.Contains(r.Out, "env:qa") || strings.Index(r.Out, "│ bad") > strings.Index(r.Out, "│ ok") {
		t.Fatal("newest first, with result and env:\n" + r.Out)
	}
	if r := cli.MustRun(t, "history", "--failed"); strings.Contains(r.Out, "echo fine") {
		t.Fatal(r.Out)
	}
	if r := cli.MustRun(t, "history", "ok", "-n", "1"); strings.Contains(r.Out, "bad") {
		t.Fatal(r.Out)
	}
}
