package e2e

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorkflowResumeAcrossRuns(t *testing.T) {
	e := newEnv(t)
	marker := filepath.Join(e.dir, "ready")
	e.config(`aliases:
  lint: echo linting
  test: echo testing
  gate: test -f ` + marker + `
  ship: echo shipped
  release:
    steps: [[lint, test], gate, ship]
`)
	r := e.run("release")
	if r.code == 0 {
		t.Fatal("gate should fail")
	}
	expect(t, r.all(), "[lint] linting", "[test] testing", "boost release --resume")
	os.WriteFile(marker, nil, 0o644)
	r = e.ok("release", "--resume")
	expect(t, r.all(), "↷ lint", "↷ test", "✔ gate", "shipped")
	if r2 := e.ok("release"); r2.code != 0 {
		t.Fatal("full run works after resume")
	}
}

func TestChainAndAgain(t *testing.T) {
	e := newEnv(t)
	e.config("aliases:\n  a: echo A\n  b: echo B\n")
	expect(t, e.ok("chain-alias", "a,b").out, "A\nB")
	e.ok("a")
	expect(t, e.ok("again").all(), "again: a", "A")
}
