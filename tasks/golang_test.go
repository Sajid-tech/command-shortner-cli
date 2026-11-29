package tasks

import "testing"

func TestGoTasks(t *testing.T) {
	got := goTasks(fixture(t, "go"))
	expectCommands(t, got, map[string]string{"build": "go build ./...", "test": "go test ./...", "run": "go run ."})
	dir := t.TempDir()
	writeAll(t, dir, map[string]string{"go.mod": "module x\n"})
	expectMissing(t, goTasks(dir), "run")
}
