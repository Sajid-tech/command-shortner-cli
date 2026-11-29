package tasks

import (
	"os"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	dir, _ := os.Getwd()
	for {
		p := filepath.Join(dir, "test", "testdata", "projects", name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("fixture %s not found", name)
		}
		dir = parent
	}
}

func byName(list []Task) map[string]Task {
	out := map[string]Task{}
	for _, t := range list {
		out[t.Name] = t
	}
	return out
}

func expectCommands(t *testing.T, got []Task, want map[string]string) {
	t.Helper()
	m := byName(got)
	for name, cmd := range want {
		if m[name].Command != cmd {
			t.Errorf("%s: got %q want %q", name, m[name].Command, cmd)
		}
	}
}

func expectMissing(t *testing.T, got []Task, names ...string) {
	t.Helper()
	m := byName(got)
	for _, n := range names {
		if _, ok := m[n]; ok {
			t.Errorf("%s should not be listed", n)
		}
	}
}
