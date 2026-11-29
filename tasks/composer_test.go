package tasks

import "testing"

func TestComposerTasks(t *testing.T) {
	got := composerTasks(fixture(t, "composer"))
	expectCommands(t, got, map[string]string{"test": "composer run-script test", "lint": "composer run-script lint"})
}
