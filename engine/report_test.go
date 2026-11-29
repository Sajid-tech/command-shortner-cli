package engine

import (
	"strings"
	"testing"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/storage"
)

func TestSlowdownWarning(t *testing.T) {
	r := newRunner(t, "aliases:\n  build: sleep 0.01\n")
	base := time.Now().Add(-time.Hour)
	for i := 0; i < 3; i++ {
		storage.AppendHistory(storage.HistoryEntry{Time: base.Add(time.Duration(i) * time.Minute), Name: "build", DurationMs: 1000})
	}
	tg, _ := r.Resolve("build")
	buf, req := Capture()
	r.report(tg, req, 0, 6*time.Second, time.Now())
	if !strings.Contains(buf.String(), "took 6.0s, usually 1.0s (6.0× slower)") {
		t.Fatal(buf.String())
	}
	if !strings.Contains(buf.String(), "build done in 6.0s") {
		t.Fatal("long runs show their time")
	}
}

func TestReportFailureAndQuiet(t *testing.T) {
	r := newRunner(t, "aliases:\n  x: echo\n")
	tg, _ := r.Resolve("x")
	buf, req := Capture()
	r.report(tg, req, 2, time.Second, time.Now())
	if !strings.Contains(buf.String(), "x failed (exit 2)") {
		t.Fatal(buf.String())
	}
	buf, req = Capture()
	req.Quiet = true
	r.report(tg, req, 0, 10*time.Second, time.Now())
	if buf.Len() != 0 {
		t.Fatal("quiet")
	}
}
