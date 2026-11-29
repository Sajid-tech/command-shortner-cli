package engine

import (
	"errors"
	"strings"
	"testing"
)

func fakeAnswer(t *testing.T, answer bool) *string {
	t.Helper()
	asked := new(string)
	old := askConfirm
	askConfirm = func(title string, def bool) (bool, error) {
		*asked = title
		return answer, nil
	}
	t.Cleanup(func() { askConfirm = old })
	return asked
}

const confirmConfig = `aliases:
  careful:
    run: echo ran
    confirm: Sure?
  danger: rm -rf /tmp/boost-test-nothing-here-xyz
  push: echo pushing
envs:
  prod: {vars: {X: "1"}}
settings:
  notify_after: -1
`

func TestConfirmNonInteractive(t *testing.T) {
	r := newRunner(t, confirmConfig)
	if _, _, err := run(t, r, "careful", Request{}); err == nil || !strings.Contains(err.Error(), "--yes") {
		t.Fatal(err)
	}
	code, out, err := run(t, r, "careful", Request{Flags: Flags{Yes: true}})
	if err != nil || code != 0 || !strings.Contains(out, "ran") {
		t.Fatal(out, err)
	}
	code, out, _ = run(t, r, "danger", Request{})
	if code != 0 || !strings.Contains(out, "running anyway") {
		t.Fatal("dangerous commands warn but run without a terminal: " + out)
	}
	if _, _, err := run(t, r, "push", Request{Flags: Flags{Env: "prod"}}); err == nil {
		t.Fatal("prod needs confirmation")
	}
	if _, _, err := run(t, r, "danger", Request{NoPrompt: true}); err == nil || !strings.Contains(err.Error(), "cannot run here") {
		t.Fatal("agents cannot confirm")
	}
}

func TestConfirmInteractive(t *testing.T) {
	r := newRunner(t, confirmConfig)
	r.Interactive = func() bool { return true }
	asked := fakeAnswer(t, false)
	if _, _, err := run(t, r, "danger", Request{}); !errors.Is(err, ErrCancelled) {
		t.Fatal(err)
	}
	if !strings.Contains(*asked, "deletes files") {
		t.Fatal(*asked)
	}
	fakeAnswer(t, true)
	if code, out, err := run(t, r, "push", Request{Flags: Flags{Env: "prod"}}); err != nil || code != 0 || !strings.Contains(out, "pushing") {
		t.Fatal(out, err)
	}
}

func TestQuestionAndMerge(t *testing.T) {
	need := confirmNeed{required: true, message: "Deploy?"}.merge(confirmNeed{required: true, message: "x", env: "PROD"})
	if need.message != "Deploy? (environment: PROD)" {
		t.Fatal(need.message)
	}
	if Question(confirmNeed{}, "drops tables") != "This command drops tables. Run it?" {
		t.Fatal("danger only")
	}
	if Question(need, "") != "Deploy? (environment: PROD)" {
		t.Fatal("confirm only")
	}
}

func TestSafetyCanBeTurnedOff(t *testing.T) {
	r := newRunner(t, "aliases:\n  danger: rm -rf /tmp/boost-test-nothing-here-xyz\nsettings:\n  safety: false\n")
	_, out, _ := run(t, r, "danger", Request{})
	if strings.Contains(out, "running anyway") {
		t.Fatal("safety off should not warn")
	}
}
