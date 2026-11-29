package engine

import (
	"errors"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil"
)

func TestResolveAliasTaskAndMissing(t *testing.T) {
	r := newRunner(t, "aliases:\n  build: echo alias-build\n")
	dir := testutil.Project(t, map[string]string{"Makefile": "build:\n\techo\ntest:\n\techo\n"})
	tg, _ := r.Resolve("build")
	if tg.Kind != KindAlias {
		t.Fatal("alias beats task")
	}
	tg, err := r.Resolve("test")
	if err != nil || tg.Kind != KindTask || tg.Task.Dir != dir || tg.StatKey() != "make:test" {
		t.Fatalf("%+v %v", tg, err)
	}
	_, err = r.Resolve("nope")
	var nf NotFoundError
	if !errors.As(err, &nf) || nf.Name != "nope" {
		t.Fatal(err)
	}
}

func TestVarNamesAndHosts(t *testing.T) {
	r := newRunner(t, `aliases:
  a: echo {{x}}
  b: echo {{y=1}}
  wf: [[a, b]]
hosts:
  web: me@host
`)
	tg, _ := r.Resolve("wf")
	names := r.VarNames(tg)
	if !names["x"] || !names["y"] {
		t.Fatalf("%v", names)
	}
	if !r.KnownHosts()["web"] {
		t.Fatal("hosts")
	}
	if (Target{Kind: KindShell, Shell: "ls"}).Template(false) != "ls" {
		t.Fatal("shell template")
	}
}
