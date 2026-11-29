package transfer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestImportLegacyFile(t *testing.T) {
	parsed, err := ParseFile(testdata(t, "legacy", "boost-commands.json"))
	if err != nil || len(parsed.Aliases) != 2 || parsed.Aliases["dps"].Run.Default != "docker ps" {
		t.Fatal(parsed, err)
	}
}

func TestImportSkipsInvalid(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.json")
	os.WriteFile(p, []byte(`{"ok":"echo","bad name":"x","empty":"","num":5}`), 0o644)
	parsed, _ := ParseFile(p)
	if len(parsed.Aliases) != 1 || len(parsed.Skipped) != 3 {
		t.Fatalf("%+v %v", parsed.Aliases, parsed.Skipped)
	}
}

func TestImportYAMLAndErrors(t *testing.T) {
	dir := t.TempDir()
	y := filepath.Join(dir, "team.yaml")
	os.WriteFile(y, []byte("aliases:\n  dev: npm run dev\n"), 0o644)
	if parsed, err := ParseFile(y); err != nil || parsed.Aliases["dev"] == nil {
		t.Fatal(err)
	}
	bad := filepath.Join(dir, "bad.json")
	os.WriteFile(bad, []byte("{nope"), 0o644)
	if _, err := ParseFile(bad); err == nil {
		t.Fatal("bad json")
	}
	if _, err := ParseFile(filepath.Join(dir, "missing.json")); err == nil {
		t.Fatal("missing file")
	}
}
