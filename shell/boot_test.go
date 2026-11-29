package shell

import (
	"runtime"
	"testing"
	"time"
)

func TestParseBootTime(t *testing.T) {
	if bt, ok := ParseLinuxBootTime("cpu 1 2 3\nbtime 1764400000\nprocesses 9\n"); !ok || bt.Unix() != 1764400000 {
		t.Fatal(bt, ok)
	}
	if _, ok := ParseLinuxBootTime("cpu 1\n"); ok {
		t.Fatal("missing btime")
	}
	if bt, ok := ParseBSDBootTime("{ sec = 1764400000, usec = 12 } Sat Nov 29 10:00:00 2026"); !ok || bt.Unix() != 1764400000 {
		t.Fatal(bt, ok)
	}
	if _, ok := ParseBSDBootTime("garbage"); ok {
		t.Fatal("garbage")
	}
}

func TestStartedBeforeBoot(t *testing.T) {
	if StartedBeforeBoot(time.Time{}) {
		t.Fatal("unknown start time is never treated as stale")
	}
	if runtime.GOOS == "linux" {
		if !StartedBeforeBoot(time.Unix(1, 0)) || StartedBeforeBoot(time.Now()) {
			t.Fatal("boot comparison")
		}
	}
}
