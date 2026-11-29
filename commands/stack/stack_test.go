package stack_test

import (
	"strings"
	"testing"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/testutil"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestStackCommands(t *testing.T) {
	setup(t, "")
	if r := cli.Run(t, "ps"); r.Code == 0 || !strings.Contains(r.Err, "no stack defined") {
		t.Fatal(r.Err)
	}
	testutil.Project(t, map[string]string{".boost.yaml": "stack:\n  worker: sh -c 'echo worker-started; sleep 30'\n"})
	cli.MustRun(t, "up", "-d")
	time.Sleep(400 * time.Millisecond)
	if r := cli.MustRun(t, "ps"); !strings.Contains(r.Out, "running") {
		t.Fatal(r.Out)
	}
	if r := cli.MustRun(t, "logs", "worker"); !strings.Contains(r.Out, "worker-started") {
		t.Fatal(r.All())
	}
	if r := cli.MustRun(t, "stop"); !strings.Contains(r.Out, "Stopped worker") {
		t.Fatal(r.Out)
	}
	if r := cli.MustRun(t, "ps"); !strings.Contains(r.Out, "stopped") {
		t.Fatal(r.Out)
	}
	if r := cli.MustRun(t, "stop"); !strings.Contains(r.Out, "Nothing was running") {
		t.Fatal(r.Out)
	}
}

func TestLogsForAliases(t *testing.T) {
	setup(t, "aliases:\n  noisy: echo saved-output\n")
	if r := cli.Run(t, "logs", "noisy"); r.Code == 0 || !strings.Contains(r.Err, "--log") {
		t.Fatal(r.Err)
	}
	cli.MustRun(t, "noisy", "--log")
	if r := cli.MustRun(t, "logs", "noisy"); !strings.Contains(r.Out, "saved-output") {
		t.Fatal(r.All())
	}
}
