package transfer

import (
	"os"
	"path/filepath"
	"testing"
)

func testdata(t *testing.T, parts ...string) string {
	t.Helper()
	dir, _ := os.Getwd()
	for {
		p := filepath.Join(append([]string{dir, "test", "testdata"}, parts...)...)
		if _, err := os.Stat(p); err == nil {
			return p
		}
		if parent := filepath.Dir(dir); parent != dir {
			dir = parent
			continue
		}
		t.Fatal("testdata not found")
	}
}
