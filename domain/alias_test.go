package domain

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func decodeAlias(t *testing.T, src string) *Alias {
	t.Helper()
	var a Alias
	if err := yaml.Unmarshal([]byte(src), &a); err != nil {
		t.Fatal(err)
	}
	return &a
}

func TestAliasShortForm(t *testing.T) {
	a := decodeAlias(t, `git status`)
	if a.Run.Default != "git status" || !a.IsSimple() || a.IsWorkflow() {
		t.Fatalf("%+v", a)
	}
	out, _ := yaml.Marshal(a)
	if strings.TrimSpace(string(out)) != "git status" {
		t.Fatalf("simple alias should marshal as a string, got %q", out)
	}
}

func TestAliasLongFormAndSynonyms(t *testing.T) {
	a := decodeAlias(t, `
run: ./deploy.sh
description: Deploy
tag: ops
confirm: true
chain: [build]
require:
  branch: main
`)
	if a.Desc != "Deploy" || !a.HasTag("OPS") || a.Confirm != "true" || len(a.Steps) != 1 || a.Require.Branch != "main" {
		t.Fatalf("%+v", a)
	}
	if a.IsSimple() {
		t.Fatal("long form is not simple")
	}
}

func TestAliasListFormIsWorkflow(t *testing.T) {
	a := decodeAlias(t, `[[lint, test], build]`)
	if !a.IsWorkflow() || a.Summary() != "workflow: [lint + test] → build" {
		t.Fatalf("%q", a.Summary())
	}
}

func TestAliasRoundTrip(t *testing.T) {
	a := &Alias{Run: RunSpec{Default: "x", Windows: "y"}, Desc: "d", Tags: StringList{"a", "b"}, Env: map[string]string{"K": "V"}, Retry: 2, Log: true, Agent: true}
	data, err := yaml.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	b := decodeAlias(t, string(data))
	if !a.Equal(b) {
		t.Fatalf("round trip changed alias:\n%s", data)
	}
}

func TestAliasCloneIsIndependent(t *testing.T) {
	a := &Alias{Run: RunSpec{Default: "x"}, Tags: StringList{"t"}}
	c := a.Clone()
	c.Tags[0] = "changed"
	if a.Tags[0] != "t" {
		t.Fatal("clone shares memory")
	}
}

func TestConfirmMessage(t *testing.T) {
	if Confirm("true").Message("fallback") != "fallback" || Confirm("Sure?").Message("x") != "Sure?" {
		t.Fatal("confirm message")
	}
	var c Confirm
	if err := yaml.Unmarshal([]byte("no"), &c); err != nil || c != "" {
		t.Fatal("no should disable confirm")
	}
}

func TestRequireDescribe(t *testing.T) {
	r := &Require{Branch: "main", CleanGit: true, Tools: StringList{"docker"}, Files: StringList{".env"}, Env: StringList{"TOKEN"}}
	got := strings.Join(r.Describe(), ", ")
	if got != "branch main, clean git, tool docker, file .env, $TOKEN" {
		t.Fatal(got)
	}
	var empty *Require
	if !empty.IsZero() || empty.Describe() != nil {
		t.Fatal("nil require")
	}
}

func TestProfileConfirm(t *testing.T) {
	if !(Profile{}).NeedsConfirm("Production") || (Profile{}).NeedsConfirm("staging") || !(Profile{Confirm: true}).NeedsConfirm("qa") {
		t.Fatal("profile confirm rules")
	}
}

func TestServiceShortForm(t *testing.T) {
	var s Service
	if err := yaml.Unmarshal([]byte(`npm start`), &s); err != nil || s.Run.Default != "npm start" {
		t.Fatal(err)
	}
}

func TestChecksKeepOrder(t *testing.T) {
	var c Checks
	if err := yaml.Unmarshal([]byte("node: \">=20\"\ndocker: running\nfiles: [.env, .npmrc]\n"), &c); err != nil {
		t.Fatal(err)
	}
	if len(c) != 3 || c[0].Key != "node" || c[1].Value[0] != "running" || len(c[2].Value) != 2 {
		t.Fatalf("%+v", c)
	}
	out, _ := yaml.Marshal(c)
	if !strings.HasPrefix(string(out), "node:") {
		t.Fatalf("order lost:\n%s", out)
	}
}

func TestSettingsDefaults(t *testing.T) {
	var s Settings
	if !s.IsZero() || !s.UpdateCheckEnabled() || !s.SafetyEnabled() || s.NotifyAfterSeconds() != 30 {
		t.Fatal("defaults")
	}
	off := false
	s = Settings{Safety: &off, NotifyAfter: -1}
	if s.SafetyEnabled() || s.NotifyAfterSeconds() != -1 {
		t.Fatal("overrides")
	}
}
