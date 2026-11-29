package e2e

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExportImportBetweenMachines(t *testing.T) {
	a := newEnv(t)
	a.config("aliases:\n  gs: git status\n  deploy:\n    run: ./d.sh\n    desc: Ship\n    tags: ops\n")
	a.ok("export", "aliases.json")
	data, _ := os.ReadFile(filepath.Join(a.dir, "aliases.json"))

	b := newEnv(t)
	p := b.write("aliases.json", string(data))
	expect(t, b.ok("import", p).out, "2 new")
	expect(t, b.ok("show", "deploy").out, "Ship", "ops")
	expect(t, b.ok("import", filepath.Join(repoRoot(), "test", "testdata", "legacy", "boost-commands.json")).out, "1 new", "1 skipped")
}

func TestPackAndClean(t *testing.T) {
	e := newEnv(t)
	expect(t, e.ok("pack", "docker").out, "Added 8 alias(es)")
	expect(t, e.ok("list", "--tag", "pack:docker").out, "dlogs")
}
