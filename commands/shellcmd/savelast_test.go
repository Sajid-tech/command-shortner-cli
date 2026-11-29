package shellcmd_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestSaveLast(t *testing.T) {
	home := setup(t, "")
	t.Setenv("HOME", t.TempDir())
	if r := cli.Run(t, "save-last", "x"); r.Code == 0 || !strings.Contains(r.Err, "boost shell") {
		t.Fatal(r.Err)
	}
	os.WriteFile(filepath.Join(home, "commands.log"), []byte("0\tkubectl get pods -A\n0\tboost list\n"), 0o644)
	r := cli.MustRun(t, "save-last", "kp")
	if !strings.Contains(r.Out, `"kp" → kubectl get pods -A`) {
		t.Fatal("boost commands themselves are skipped: " + r.Out)
	}
	ws, _ := config.Load()
	if ws.Global.Aliases["kp"].Run.Default != "kubectl get pods -A" {
		t.Fatal("saved")
	}
	if r := cli.Run(t, "save", "kp"); r.Code == 0 || !strings.Contains(r.Err, "already exists") {
		t.Fatal(r.Err)
	}
	if r := cli.Run(t, "save-last"); r.Code == 0 || !strings.Contains(r.Err, "boost save-last kgp") {
		t.Fatal("suggests a name: " + r.Err)
	}
}
