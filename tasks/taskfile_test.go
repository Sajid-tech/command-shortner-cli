package tasks

import "testing"

func TestTaskfileTasks(t *testing.T) {
	got := taskfileTasks(fixture(t, "taskfile"))
	expectCommands(t, got, map[string]string{"build": "task build", "test": "task test"})
	expectMissing(t, got, "helper")
	if byName(got)["build"].Desc != "Build the app" {
		t.Fatal("desc")
	}
}
