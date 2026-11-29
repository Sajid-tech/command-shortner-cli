package config

import (
	"path/filepath"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil"
)

func workspace(t *testing.T) (*Workspace, string) {
	t.Helper()
	home := testutil.Home(t)
	testutil.WriteConfig(t, home, `
aliases:
  gs: git status
  only-global: echo g
envs:
  staging: {vars: {A: global}}
hosts:
  web: global@host
mcp:
  allow: [only-global]
`)
	proj := t.TempDir()
	testutil.Files(t, proj, map[string]string{
		".boost.yaml": `
aliases:
  gs: git status -sb
  dev: npm run dev
  api:
    run: npm start
    cwd: api
  bot:
    run: echo bot
    agent: true
envs:
  staging: {vars: {A: project}}
  qa: {}
hosts:
  web: project@host
stack:
  db: postgres
setup:
  steps: [npm install]
`,
		"src/.keep": "",
	})
	ws, err := LoadFrom(filepath.Join(proj, "src"))
	if err != nil {
		t.Fatal(err)
	}
	return ws, proj
}

func TestProjectAliasesWin(t *testing.T) {
	ws, _ := workspace(t)
	a, scope, ok := ws.Lookup("gs")
	if !ok || scope != ScopeProject || a.Run.Default != "git status -sb" {
		t.Fatal("project alias should win")
	}
	if _, scope, _ := ws.Lookup("only-global"); scope != ScopeGlobal {
		t.Fatal("global alias")
	}
	if _, ok := ws.LookupIn("gs", ScopeGlobal); !ok {
		t.Fatal("LookupIn global")
	}
}

func TestEntriesAreMergedAndSorted(t *testing.T) {
	ws, _ := workspace(t)
	names := ws.Names()
	want := []string{"api", "bot", "dev", "gs", "only-global"}
	if len(names) != len(want) {
		t.Fatalf("%v", names)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("%v", names)
		}
	}
}

func TestMergedSections(t *testing.T) {
	ws, _ := workspace(t)
	if p, _ := ws.Profile("staging"); p.Vars["A"] != "project" {
		t.Fatal("project profile wins")
	}
	if n := ws.ProfileNames(); len(n) != 2 {
		t.Fatalf("%v", n)
	}
	if ws.Hosts()["web"][0] != "project@host" {
		t.Fatal("hosts")
	}
	if ws.Stack()["db"] == nil || ws.Setup().Steps[0] != "npm install" {
		t.Fatal("stack/setup")
	}
	allowed := ws.AgentAllowed()
	if !allowed["bot"] || !allowed["only-global"] || allowed["dev"] {
		t.Fatalf("%v", allowed)
	}
}

func TestResolveCwd(t *testing.T) {
	ws, proj := workspace(t)
	if got := ws.ResolveCwd(ws.Project.Aliases["dev"], ScopeProject); got != proj {
		t.Fatalf("project aliases run from the root, got %s", got)
	}
	if got := ws.ResolveCwd(ws.Project.Aliases["api"], ScopeProject); got != filepath.Join(proj, "api") {
		t.Fatal(got)
	}
	if got := ws.ResolveCwd(ws.Global.Aliases["gs"], ScopeGlobal); got != "" {
		t.Fatal("global without cwd runs here")
	}
	if ScopeProject.Label() != "project" || ScopeGlobal.Label() != "global" {
		t.Fatal("labels")
	}
}
