package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func copyFixture(t *testing.T, name, dst string) {
	t.Helper()
	src := filepath.Join(repoRoot(), "test", "testdata", "projects", name)
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, en := range entries {
		data, _ := os.ReadFile(filepath.Join(src, en.Name()))
		os.WriteFile(filepath.Join(dst, en.Name()), data, 0o644)
	}
}

func TestTasksAreFoundAndRun(t *testing.T) {
	e := newEnv(t)
	copyFixture(t, "node", e.dir)
	copyFixture(t, "make", e.dir)
	expect(t, e.ok("tasks").out, "dev", "pnpm", "make:build", "clean")
	if _, err := exec.LookPath("make"); err == nil {
		expect(t, e.ok("make:build").out, "make build")
	}
	sub := filepath.Join(e.dir, "src", "deep")
	os.MkdirAll(sub, 0o755)
	e.write(".boost.yaml", "aliases: {}\n")
	expect(t, e.runIn(sub, "tasks").out, "make:build")
}

func TestProjectAliasesFromSubfolders(t *testing.T) {
	e := newEnv(t)
	e.config("aliases:\n  where: echo global\n")
	e.write(".boost.yaml", "aliases:\n  where: pwd\n")
	sub := filepath.Join(e.dir, "a", "b")
	os.MkdirAll(sub, 0o755)
	out := e.runIn(sub, "where").out
	real, _ := filepath.EvalSymlinks(e.dir)
	if out != e.dir+"\n" && out != real+"\n" {
		t.Fatalf("project aliases run from the project root, got %q", out)
	}
	expect(t, e.runIn(t.TempDir(), "where").out, "global")
}
