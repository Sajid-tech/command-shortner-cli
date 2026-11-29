package share_test

import (
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestPack(t *testing.T) {
	setup(t, "aliases:\n  gs: my own status\n")
	if r := cli.MustRun(t, "pack"); !strings.Contains(r.Out, "docker") || !strings.Contains(r.Out, "k8s") {
		t.Fatal(r.Out)
	}
	if r := cli.MustRun(t, "pack", "git", "--show"); !strings.Contains(r.Out, "(you have one)") {
		t.Fatal(r.Out)
	}
	r := cli.MustRun(t, "pack", "git")
	if !strings.Contains(r.Out, "Kept your own: gs") {
		t.Fatal(r.Out)
	}
	ws, _ := config.Load()
	if ws.Global.Aliases["gs"].Run.Default != "my own status" || !ws.Global.Aliases["gco"].HasTag("pack:git") {
		t.Fatal("packs never replace your aliases")
	}
	if r := cli.Run(t, "pack", "nope"); r.Code == 0 {
		t.Fatal("unknown pack")
	}
}
