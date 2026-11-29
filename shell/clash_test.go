package shell

import (
	"errors"
	"strings"
	"testing"
)

func fakePath(t *testing.T, programs ...string) {
	t.Helper()
	old := LookPath
	t.Cleanup(func() { LookPath = old })
	LookPath = func(name string) (string, error) {
		for _, p := range programs {
			if p == name {
				return "/usr/bin/" + name, nil
			}
		}
		return "", errors.New("not found")
	}
}

func TestFindClash(t *testing.T) {
	fakePath(t, "date", "git")
	cases := map[string]string{"date": "a program (/usr/bin/date)", "cd": "a shell command", "CD": "a shell command", "export": "a shell command", "dir": "a shell command"}
	for name, reason := range cases {
		c, found := FindClash(name)
		if !found || c.Reason != reason {
			t.Errorf("%s: %+v %v", name, c, found)
		}
	}
	for _, free := range []string{"deploy", "gs", "today"} {
		if _, found := FindClash(free); found {
			t.Errorf("%s should be free", free)
		}
	}
}

func TestClashMessage(t *testing.T) {
	fakePath(t, "date")
	c, _ := FindClash("date")
	msg := c.Message()
	for _, want := range []string{`"date" is already a program`, "boost date"} {
		if !strings.Contains(msg, want) {
			t.Errorf("missing %q in %q", want, msg)
		}
	}
}
