package e2e

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestUpgradeFromVersion2(t *testing.T) {
	e := newEnv(t)
	legacy, _ := os.ReadFile(filepath.Join(repoRoot(), "test", "testdata", "legacy", "config.json"))
	vars := map[string]string{}
	for _, v := range e.vars {
		k, val, _ := strings.Cut(v, "=")
		vars[k] = val
	}
	dir := filepath.Join(vars["XDG_CONFIG_HOME"], "command-shortner-nodejs")
	if runtime.GOOS == "darwin" {
		dir = filepath.Join(vars["HOME"], "Library", "Preferences", "command-shortner-nodejs")
	}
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
