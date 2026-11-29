package storage

import (
	"os"
	"testing"
	"time"
)

func TestHistoryAppendAndRead(t *testing.T) {
	t.Setenv("BOOST_HOME", t.TempDir())
	if _, ok := LastRun(); ok {
		t.Fatal("empty history")
	}
	now := time.Now()
	AppendHistory(HistoryEntry{Time: now, Name: "a", ExitCode: 0, DurationMs: 1500})
	AppendHistory(HistoryEntry{Time: now, Name: "b", ExitCode: 2, LogFile: "/tmp/b.log"})
	AppendHistory(HistoryEntry{Time: now, Name: "c", ExitCode: 0})
	entries, err := ReadHistory()
	if err != nil || len(entries) != 3 || entries[0].Duration() != 1500*time.Millisecond {
		t.Fatalf("%v %v", entries, err)
	}
	if last, _ := LastRun(); last.Name != "c" {
		t.Fatal("last run")
	}
	if f, _ := LastFailed(); f.Name != "b" {
		t.Fatal("last failed")
	}
	if l, ok := LastWithLog("b"); !ok || l.LogFile == "" {
		t.Fatal("last with log")
	}
}

func TestHistorySkipsBrokenLines(t *testing.T) {
	t.Setenv("BOOST_HOME", t.TempDir())
	AppendHistory(HistoryEntry{Name: "ok"})
	f, _ := os.OpenFile(HistoryFile(), os.O_APPEND|os.O_WRONLY, 0o644)
	f.WriteString("{broken\n")
	f.Close()
	entries, _ := ReadHistory()
	if len(entries) != 1 {
		t.Fatalf("%v", entries)
	}
}

func TestTypicalDuration(t *testing.T) {
	t.Setenv("BOOST_HOME", t.TempDir())
	base := time.Now().Add(-time.Hour)
	for i, ms := range []int64{100, 300, 200, 9000} {
		code := 0
		if ms == 9000 {
			code = 1
		}
		AppendHistory(HistoryEntry{Time: base.Add(time.Duration(i) * time.Minute), Name: "build", DurationMs: ms, ExitCode: code})
	}
	d, ok := TypicalDuration("build", time.Now())
	if !ok || d != 200*time.Millisecond {
		t.Fatalf("%v %v", d, ok)
	}
	if _, ok := TypicalDuration("other", time.Now()); ok {
		t.Fatal("needs at least 3 runs")
	}
}

func TestTrimHistory(t *testing.T) {
	t.Setenv("BOOST_HOME", t.TempDir())
	for i := 0; i < 10; i++ {
		AppendHistory(HistoryEntry{Name: "x"})
	}
	TrimHistory(4)
	entries, _ := ReadHistory()
	if len(entries) != 4 {
		t.Fatal(len(entries))
	}
}
