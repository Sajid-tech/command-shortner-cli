package tasks

import "testing"

func TestComposeTasks(t *testing.T) {
	got := composeTasks(fixture(t, "compose"))
	expectCommands(t, got, map[string]string{"db": "docker compose up db", "api": "docker compose up api"})
	if got[0].Source != "docker" {
		t.Fatal("source")
	}
}
