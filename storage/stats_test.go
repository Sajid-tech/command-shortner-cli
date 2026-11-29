package storage

import (
	"testing"
	"time"
)

func newState(t *testing.T) *State {
	t.Helper()
	t.Setenv("BOOST_HOME", t.TempDir())
	return LoadState()
}

func TestRecordRunAndAverage(t *testing.T) {
	s := newState(t)
	s.RecordRun("gs", 100*time.Millisecond)
	s.RecordRun("gs", 300*time.Millisecond)
	st := s.Stat("gs")
	if st.Runs != 2 || st.Average() != 200*time.Millisecond || st.LastUsed.IsZero() {
		t.Fatalf("%+v", st)
	}
	if (&AliasStats{}).Average() != 0 {
		t.Fatal("zero runs")
	}
}

func TestStateSaveAndLoad(t *testing.T) {
	s := newState(t)
	s.MarkCreated("a")
	s.RecordRun("a", time.Second)
	s.AddSecretName("TOKEN")
	s.AddSecretName("TOKEN")
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	again := LoadState()
	if again.Stat("a").Runs != 1 || again.Stat("a").Created.IsZero() || len(again.Secrets) != 1 {
		t.Fatalf("%+v", again)
	}
	again.RemoveSecretName("TOKEN")
	if len(again.Secrets) != 0 {
		t.Fatal("remove secret")
	}
}

func TestRenameAndUnused(t *testing.T) {
	s := newState(t)
	s.RecordRun("old", time.Second)
	s.Rename("old", "new")
	if _, ok := s.Stats["old"]; ok || s.Stat("new").Runs != 1 {
		t.Fatal("rename")
	}
	s.Stat("stale").LastUsed = time.Now().Add(-100 * 24 * time.Hour)
	s.Stat("neverused").Created = time.Now().Add(-100 * 24 * time.Hour)
	s.Stat("fresh").Created = time.Now()
	got := s.Unused([]string{"new", "stale", "neverused", "fresh"}, time.Now().Add(-90*24*time.Hour))
	if len(got) != 2 || got[0] != "stale" || got[1] != "neverused" {
		t.Fatalf("%v", got)
	}
}
