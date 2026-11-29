package project_test

import (
	"os"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestSetupFixesProblems(t *testing.T) {
	setup(t, "")
	dir := testutil.Project(t, map[string]string{".boost.yaml": "aliases:\n  prep: touch prepared\nsetup:\n  check:\n    files: [.env, prepared]\n  steps:\n    - cp .env.example .env\n    - prep\n", ".env.example": "A=1\n", "sub/.keep": ""})
	t.Chdir(dir + "/sub")
	r := cli.MustRun(t, "setup")
	if !strings.Contains(r.Out, "Project is ready") {
		t.Fatal(r.All())
	}
	for _, f := range []string{"/.env", "/prepared"} {
		if _, err := os.Stat(dir + f); err != nil {
			t.Errorf("%s not created in the project root", f)
		}
	}
}

func TestSetupStopsOnFailure(t *testing.T) {
	setup(t, "")
	testutil.Project(t, map[string]string{".boost.yaml": "setup:\n  steps: [\"exit 3\", \"touch never\"]\n"})
	r := cli.Run(t, "setup")
	if r.Code != 3 || !strings.Contains(r.Err, "stopped at step 1") {
		t.Fatal(r.All())
	}
	if _, err := os.Stat("never"); err == nil {
		t.Fatal("later steps must not run")
	}
	setup(t, "")
	if r := cli.Run(t, "setup"); r.Code == 0 {
		t.Fatal("no setup section")
	}
}
