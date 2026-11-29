package tasks

import "testing"

func TestMakeTasks(t *testing.T) {
	got := makeTasks(fixture(t, "make"))
	expectCommands(t, got, map[string]string{"build": "make build", "clean": "make clean"})
	expectMissing(t, got, ".PHONY", "%.o", "VERSION", "dist/app")
	m := byName(got)
	if m["build"].Desc != "Build the binary" || m["clean"].Desc != "Remove build output" {
		t.Fatalf("%+v", m)
	}
}
