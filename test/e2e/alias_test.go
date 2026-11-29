package e2e

import "testing"

func TestAliasLifecycle(t *testing.T) {
	e := newEnv(t)
	if r := e.ok("--version"); r.out != "boost 9.9.9-e2e\n" {
		t.Fatalf("%q", r.out)
	}
	e.ok("add", "hello", "echo hello world")
	expect(t, e.ok("hello").out, "hello world")
	expect(t, e.ok("run", "hello").out, "hello world")
	expect(t, e.ok("list").out, "hello", "echo hello world")
	e.ok("edit", "hello", "--run", "echo changed", "--desc", "Says hi")
	expect(t, e.ok("show", "hello").out, "echo changed", "Says hi", "2 times")
	e.ok("rename", "hello", "hi")
	e.ok("remove", "hi")
	if r := e.run("hi"); r.code != 1 {
		t.Fatal("removed alias should not run")
	}
	e.ok("undo")
	expect(t, e.ok("hi").out, "changed")
}

func TestMultiWordCommandsRunCorrectly(t *testing.T) {
	e := newEnv(t)
	e.ok("add", "multi", "echo one two && echo three")
	expect(t, e.ok("multi").out, "one two\nthree")
}

func TestExtraArgumentsAndExitCodes(t *testing.T) {
	e := newEnv(t)
	e.config("aliases:\n  args: printf '[%s]' base\n  fail: exit 9\n")
	expect(t, e.ok("args", "two words", "-x").out, "[base][two words][-x]")
	if r := e.run("fail"); r.code != 9 {
		t.Fatalf("exit code should pass through, got %d", r.code)
	}
}
