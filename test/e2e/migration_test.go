package e2e

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestUpgradeFromVersion2(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("legacy path layout differs")
	}
	e := newEnv(t)
	legacy, _ := os.ReadFile(filepath.Join(repoRoot(), "test", "testdata", "legacy", "config.json"))
	var userHome string
	for _, v := range e.vars {
		if strings.HasPrefix(v, "XDG_CONFIG_HOME=") {
			userHome = strings.TrimPrefix(v, "XDG_CONFIG_HOME=")
		}
	}
	dir := filepath.Join(userHome, "command-shortner-nodejs")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "config.json"), legacy, 0o644)
	r := e.ok("list")
	expect(t, r.all(), "Imported 2 alias(es)", "gs", "git status", "dps")
	r = e.ok("list")
	if strings.Contains(r.all(), "Imported") {
		t.Fatal("migration happens only once")
	}
	expect(t, e.ok("stats").out, "gs", "7")
}
