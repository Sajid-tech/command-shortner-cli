package shared

import (
	"errors"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/shell"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

func fakeEnvironment(t *testing.T, interactive bool, choices []string, names []string, programs ...string) {
	t.Helper()
	oldLook, oldAsk, oldChoice, oldName := shell.LookPath, canAsk, askChoice, askName
	t.Cleanup(func() { shell.LookPath, canAsk, askChoice, askName = oldLook, oldAsk, oldChoice, oldName })
	shell.LookPath = func(name string) (string, error) {
		for _, p := range programs {
			if p == name {
				return "/usr/bin/" + name, nil
			}
		}
		return "", errors.New("not found")
	}
	canAsk = func() bool { return interactive }
	askChoice = func(string, []ui.Option, bool) (string, error) {
		c := choices[0]
		choices = choices[1:]
		return c, nil
	}
	askName = func(string, string, string) (string, error) {
		n := names[0]
		names = names[1:]
		return n, nil
	}
}

func TestChooseNameNoClash(t *testing.T) {
	fakeEnvironment(t, true, nil, nil)
	if got, err := ChooseName("deploy", nil); err != nil || got != "deploy" {
		t.Fatal(got, err)
	}
}

func TestChooseNameWithoutTerminalKeepsAndWarns(t *testing.T) {
	fakeEnvironment(t, false, nil, nil, "date")
	_, errOut, restore := ui.Capture()
	got, err := ChooseName("date", nil)
	restore()
	if err != nil || got != "date" || !strings.Contains(errOut.String(), "boost date") {
		t.Fatal(got, err, errOut.String())
	}
}

func TestChooseNamePickDifferent(t *testing.T) {
	fakeEnvironment(t, true, []string{choosePick, choosePick}, []string{"bad name", "taken", "ls", "today"}, "date", "ls")
	taken := func(n string) bool { return n == "taken" }
	_, errOut, restore := ui.Capture()
	got, err := ChooseName("date", taken)
	restore()
	if err != nil || got != "today" {
		t.Fatal(got, err)
	}
	for _, want := range []string{"can only use", `"taken" already exists`, `"ls" is already a program`} {
		if !strings.Contains(errOut.String(), want) {
			t.Errorf("missing %q in\n%s", want, errOut.String())
		}
	}
}

func TestChooseNameKeep(t *testing.T) {
	fakeEnvironment(t, true, []string{chooseKeep}, nil, "date")
	if got, _ := ChooseName("date", nil); got != "date" {
		t.Fatal(got)
	}
}

func TestClashingNames(t *testing.T) {
	fakeEnvironment(t, false, nil, nil, "gs", "gc")
	if got := ClashingNames([]string{"gs", "gl", "gc", "cd"}); strings.Join(got, ",") != "gs,gc,cd" {
		t.Fatal(got)
	}
}
