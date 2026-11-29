package run_test

import (
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestFindNeedsTerminal(t *testing.T) {
	setup(t, "aliases:\n  deploy: echo d\n")
	r := cli.Run(t, "find", "dep")
	if r.Code == 0 || !strings.Contains(r.Err, "interactive terminal") {
		t.Fatal(r.Err)
	}
}
