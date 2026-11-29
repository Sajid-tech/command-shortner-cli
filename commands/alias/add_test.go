package alias_test

import (
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestAddSimpleAndJoinedArgs(t *testing.T) {
	setup(t, "")
	cli.MustRun(t, "add", "gs", "git status")
	cli.MustRun(t, "add", "multi", "echo", "hello", "world")
	ws := load(t)
	if ws.Global.Aliases["gs"].Run.Default != "git status" || ws.Global.Aliases["multi"].Run.Default != "echo hello world" {
		t.Fatal("add")
	}
}

func TestAddWithAllOptions(t *testing.T) {
	setup(t, "")
	r := cli.MustRun(t, "add", "deploy", "./deploy.sh {{target=staging}}", "--desc", "Deploy it", "--tag", "ops,ci", "--cwd", "/srv",
		"--env", "A=1", "--confirm", "Sure?", "--require-branch", "main", "--require-clean", "--log", "--agent")
	if !strings.Contains(r.Out, "boost deploy target=...") {
		t.Fatal("placeholder hint: " + r.Out)
	}
	a := load(t).Global.Aliases["deploy"]
	if a.Desc != "Deploy it" || len(a.Tags) != 2 || a.Cwd != "/srv" || a.Env["A"] != "1" || a.Confirm != "Sure?" ||
		a.Require.Branch != "main" || !a.Require.CleanGit || !a.Log || !a.Agent {
		t.Fatalf("%+v", a)
	}
}

func TestAddOSVariantsAndChain(t *testing.T) {
	setup(t, "")
	cli.MustRun(t, "add", "ip", "--linux", "ip a", "--mac", "ifconfig", "--windows", "ipconfig")
	cli.MustRun(t, "add", "release", "--chain", "lint+test,build", "--retry", "2", "--continue-on-error")
	ws := load(t)
	if ws.Global.Aliases["ip"].Run.Darwin != "ifconfig" {
		t.Fatal("os")
	}
	rel := ws.Global.Aliases["release"]
	if len(rel.Steps) != 2 || !rel.Steps[0].Parallel() || rel.Retry != 2 || !rel.ContinueOnError {
		t.Fatalf("%+v", rel)
	}
}

func TestAddErrors(t *testing.T) {
	setup(t, "aliases:\n  gs: git status\n")
	cases := [][]string{
		{"add", "gs", "other"},
		{"add", "bad name", "x"},
		{"add", "nocmd"},
		{"add", "x", "y", "--env", "NOEQUALS"},
		{"add", "p", "x", "--project"},
	}
	wants := []string{"already exists", "can only use", "missing command", "KEY=VALUE", "boost init"}
	for i, c := range cases {
		r := cli.Run(t, c...)
		if r.Code == 0 || !strings.Contains(r.Err, wants[i]) {
			t.Errorf("%v: code=%d %s", c, r.Code, r.Err)
		}
	}
	cli.MustRun(t, "add", "gs", "git status -sb", "--force")
	if load(t).Global.Aliases["gs"].Run.Default != "git status -sb" {
		t.Fatal("--force replaces")
	}
}

func TestAddProjectAndReservedName(t *testing.T) {
	setup(t, "")
	dir := testutil.Project(t, map[string]string{".boost.yaml": "aliases: {}\n"})
	cli.MustRun(t, "add", "dev", "npm run dev", "--project")
	if !strings.Contains(testutil.ReadFile(t, dir+"/.boost.yaml"), "dev: npm run dev") {
		t.Fatal("project file")
	}
	r := cli.MustRun(t, "add", "list", "echo mine")
	if !strings.Contains(r.Err, "boost run list") {
		t.Fatal("reserved names warn: " + r.Err)
	}
}

func TestAddWarnsAboutClashingNames(t *testing.T) {
	setup(t, "")
	r := cli.MustRun(t, "add", "cd", "echo not really cd")
	if !strings.Contains(r.Err, `"cd" is already a shell command`) || !strings.Contains(r.Err, "boost cd") {
		t.Fatal(r.Err)
	}
	if load(t).Global.Aliases["cd"] == nil {
		t.Fatal("without a terminal the alias is still saved")
	}
}
