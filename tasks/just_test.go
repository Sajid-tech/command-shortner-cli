package tasks

import "testing"

func TestJustTasks(t *testing.T) {
	got := justTasks(fixture(t, "just"))
	expectCommands(t, got, map[string]string{"lint": "just lint", "test": "just test"})
	expectMissing(t, got, "_private", "set", "alias", "l")
	if byName(got)["lint"].Desc != "Run the linter" {
		t.Fatal("desc")
	}
}
