package alias_test

import (
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestCopyRendersValuesButNotSecrets(t *testing.T) {
	setup(t, "aliases:\n  call: curl {{secret:T}} {{url}}\n  wf: [a, b]\n")
	t.Setenv("PATH", t.TempDir())
	r := cli.Run(t, "copy", "call", "url=x.io", "-v")
	if !strings.Contains(r.Out, "curl {{secret:T}} x.io -v") {
		t.Fatal("prints the command when no clipboard is available:\n" + r.All())
	}
	if r := cli.Run(t, "copy", "wf"); r.Code == 0 || !strings.Contains(r.Err, "workflow") {
		t.Fatal(r.Err)
	}
	if r := cli.Run(t, "copy", "call"); r.Code == 0 || !strings.Contains(r.Err, "url=") {
		t.Fatal("missing values")
	}
	if r := cli.Run(t, "copy", "--help"); r.Code != 0 || !strings.Contains(r.Out, "clipboard") {
		t.Fatal(r.All())
	}
}
