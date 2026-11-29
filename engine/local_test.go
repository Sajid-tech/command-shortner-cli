package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalExitCodesEnvAndCwd(t *testing.T) {
	dir := t.TempDir()
	r := newRunner(t, `aliases:
  ok: echo hello world
  fail: exit 3
  where:
    run: pwd && echo $GREETING
    cwd: `+dir+`
    env: {GREETING: hi}
`)
	if code, out, _ := run(t, r, "ok", Request{}); code != 0 || !strings.Contains(out, "hello world") {
		t.Fatal(out)
	}
	if code, out, _ := run(t, r, "fail", Request{}); code != 3 || !strings.Contains(out, "failed (exit 3)") {
		t.Fatal(code, out)
	}
	_, out, _ := run(t, r, "where", Request{})
	real, _ := filepath.EvalSymlinks(dir)
	if !strings.Contains(out, real) && !strings.Contains(out, dir) || !strings.Contains(out, "hi") {
		t.Fatal(out)
	}
}

func TestLocalLogging(t *testing.T) {
	r := newRunner(t, "aliases:\n  logged:\n    run: echo captured\n    log: true\n")
	run(t, r, "logged", Request{})
	entries, _ := os.ReadDir(filepath.Join(os.Getenv("BOOST_HOME"), "logs"))
	if len(entries) != 1 {
		t.Fatalf("%v", entries)
	}
	data, _ := os.ReadFile(filepath.Join(os.Getenv("BOOST_HOME"), "logs", entries[0].Name()))
	if !strings.Contains(string(data), "captured") || !strings.Contains(string(data), "[exit 0") {
		t.Fatal(string(data))
	}
}

func TestDryRunDoesNotExecute(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "touched")
	r := newRunner(t, "aliases:\n  t:\n    run: touch "+marker+"\n    env: {A: b}\n")
	_, out, _ := run(t, r, "t", Request{Flags: Flags{DryRun: true}})
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("dry run executed the command")
	}
	if !strings.Contains(out, "Would run: touch") || !strings.Contains(out, "env  A=b") {
		t.Fatal(out)
	}
}
