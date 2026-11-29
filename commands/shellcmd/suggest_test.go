package shellcmd_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestSuggest(t *testing.T) {
	home := setup(t, "aliases:\n  dps: docker ps --all --format table\n")
	t.Setenv("HOME", t.TempDir())
	if r := cli.MustRun(t, "suggest"); !strings.Contains(r.Err, "Could not read your shell history") {
		t.Fatal(r.All())
	}
	log := "0\tdocker compose logs -f --tail=100 api\n0\tdocker compose logs -f --tail=100 api\n0\tdocker compose logs -f --tail=100 api\n" +
		"0\tdocker ps --all --format table\n0\tdocker ps --all --format table\n0\tdocker ps --all --format table\n"
	os.WriteFile(filepath.Join(home, "commands.log"), []byte(log), 0o644)
	r := cli.MustRun(t, "suggest")
	if !strings.Contains(r.Out, "boost add dcla 'docker compose logs -f --tail=100 api'") || strings.Contains(r.Out, "docker ps") {
		t.Fatal("suggests repeated commands, skipping ones already saved:\n" + r.Out)
	}
	if r := cli.MustRun(t, "suggest", "--min", "10"); !strings.Contains(r.Out, "No repeated long commands") {
		t.Fatal(r.Out)
	}
}
