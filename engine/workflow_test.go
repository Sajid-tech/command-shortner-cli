package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkflowResume(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "ok")
	r := newRunner(t, `aliases:
  a: echo step-a
  b: echo step-b
  check: test -f `+marker+`
  wf:
    steps: [[a, b], check, "echo final"]
`)
	code, out, err := run(t, r, "wf", Request{})
	if err != nil || code == 0 || !strings.Contains(out, "--resume") {
		t.Fatalf("code=%d err=%v\n%s", code, err, out)
	}
	if p := r.State.Workflows["wf"]; p == nil || p.Failed != "check" || len(p.Done) != 2 {
		t.Fatalf("%+v", p)
	}
	os.WriteFile(marker, nil, 0o644)
	code, out, err = run(t, r, "wf", Request{Flags: Flags{Resume: true}})
	if err != nil || code != 0 || strings.Contains(out, "step-a") || !strings.Contains(out, "final") || !strings.Contains(out, "↷ a") {
		t.Fatalf("%d %v\n%s", code, err, out)
	}
	if _, ok := r.State.Workflows["wf"]; ok {
		t.Fatal("progress is cleared after success")
	}
}

func TestWorkflowContinueOnErrorAndRetry(t *testing.T) {
	counter := filepath.Join(t.TempDir(), "n")
	r := newRunner(t, `aliases:
  bad: exit 1
  flaky: echo x >> `+counter+` && test $(wc -l < `+counter+`) -ge 2
  keepgoing:
    steps: [bad, "echo after"]
    continue_on_error: true
  retrying:
    steps: [flaky]
    retry: 2
`)
	code, out, _ := run(t, r, "keepgoing", Request{})
	if code == 0 || !strings.Contains(out, "after") {
		t.Fatal("continue_on_error should run later steps but still fail:", out)
	}
	code, out, _ = run(t, r, "retrying", Request{})
	if code != 0 || !strings.Contains(out, "retrying flaky") {
		t.Fatal(out)
	}
}

func TestWorkflowLoopAndDryRun(t *testing.T) {
	r := newRunner(t, "aliases:\n  loop: [loop]\n  wf: [\"echo one\", \"echo two\"]\n")
	if _, _, err := run(t, r, "loop", Request{}); err == nil || !strings.Contains(err.Error(), "loop") {
		t.Fatal(err)
	}
	_, out, _ := run(t, r, "wf", Request{Flags: Flags{DryRun: true}})
	if !strings.Contains(out, "Would run workflow wf") || !strings.Contains(out, "Would run: echo two") {
		t.Fatal(out)
	}
}

func TestWorkflowSharesValues(t *testing.T) {
	r := newRunner(t, "aliases:\n  a: echo A={{v}}\n  b: echo B={{v}}\n  wf: [[a, b]]\n")
	_, out, err := run(t, r, "wf", Request{Values: map[string]string{"v": "7"}})
	if err != nil || !strings.Contains(out, "A=7") || !strings.Contains(out, "B=7") {
		t.Fatal(out, err)
	}
}
