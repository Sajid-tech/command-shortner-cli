package storage

import "testing"

func TestWorkflowProgress(t *testing.T) {
	s := newState(t)
	s.SaveProgress("release", []string{"lint", "test"}, "push")
	s.Save()
	again := LoadState()
	done := again.Progress("release")
	if !done["lint"] || !done["test"] || done["push"] || again.Workflows["release"].Failed != "push" {
		t.Fatalf("%v", done)
	}
	again.ClearProgress("release")
	if len(again.Progress("release")) != 0 {
		t.Fatal("clear")
	}
}
