package ui

import (
	"strings"
	"testing"
)

func TestTable(t *testing.T) {
	out := StripANSI(Table([]string{"Alias", "Command"}, [][]string{{"gs", "git status"}, {"dps", "docker ps"}}))
	for _, want := range []string{"Alias", "Command", "gs", "git status", "dps", "╭", "╯"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if len(strings.Split(strings.TrimSpace(out), "\n")) != 6 {
		t.Fatalf("unexpected layout:\n%s", out)
	}
}

func TestBox(t *testing.T) {
	out := StripANSI(Box("Title", "line one", "line two"))
	if !strings.Contains(out, "Title") || !strings.Contains(out, "line two") || !strings.HasPrefix(out, "╭") {
		t.Fatalf("\n%s", out)
	}
}
