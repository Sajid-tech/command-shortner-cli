package engine

import (
	"context"
	"strings"
	"testing"
)

func TestRunParallel(t *testing.T) {
	r := newRunner(t, "aliases:\n  slow: sleep 0.2 && echo slow-done\n  fast: echo fast-done\n  bad: exit 4\n")
	buf, req := Capture()
	codes, err := r.runParallel(context.Background(), []string{"slow", "fast", "bad"}, req, 0)
	if err != nil {
		t.Fatal(err)
	}
	if codes[0] != 0 || codes[1] != 0 || codes[2] != 4 {
		t.Fatal(codes)
	}
	out := buf.String()
	if !strings.Contains(out, "[slow] slow-done") || !strings.Contains(out, "[fast] fast-done") {
		t.Fatal(out)
	}
	if strings.Index(out, "fast-done") > strings.Index(out, "slow-done") {
		t.Fatal("steps should really run at the same time")
	}
}
