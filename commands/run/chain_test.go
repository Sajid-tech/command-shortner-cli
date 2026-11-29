package run_test

import (
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestChain(t *testing.T) {
	setup(t, "aliases:\n  a: echo step-a\n  b: echo step-b\n  bad: exit 2\n")
	r := cli.MustRun(t, "chain-alias", "a,b")
	if strings.Index(r.Out, "step-a") > strings.Index(r.Out, "step-b") || !strings.Contains(r.Err, "chain finished") {
		t.Fatal(r.All())
	}
	if r := cli.Run(t, "chain", "bad,a"); r.Code != 2 || strings.Contains(r.Out, "step-a") {
		t.Fatal("stops at the first failure")
	}
	if r := cli.Run(t, "chain", "bad,a", "--continue-on-error"); r.Code != 2 || !strings.Contains(r.Out, "step-a") {
		t.Fatal(r.All())
	}
	if r := cli.Run(t, "chain", "a,ghost"); r.Code != 1 {
		t.Fatal("unknown alias")
	}
	if r := cli.Run(t, "chain", " , "); r.Code == 0 {
		t.Fatal("empty chain")
	}
}
