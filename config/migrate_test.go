package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/testutil"
)

const legacyJSON = `{"commands":{"gs":"git status","bad name":"x","blank":""},"stats":{"gs":4},"settings":{"shellOverride":"/bin/zsh"}}`

func TestMigrateLegacyData(t *testing.T) {
	f := &File{}
	m, ok := MigrateLegacyData([]byte(legacyJSON), f)
	if !ok || m.Aliases != 1 || m.Stats["gs"] != 4 || f.Settings.Shell != "/bin/zsh" || f.Aliases["gs"].Run.Default != "git status" {
		t.Fatalf("%+v %+v", m, f)
	}
	if _, ok := MigrateLegacyData([]byte("not json"), &File{}); ok {
		t.Fatal("bad json")
	}
}

func TestLoadMigratesOnce(t *testing.T) {
	testutil.Home(t)
	if runtime.GOOS != "linux" {
		t.Skip("legacy path layout differs")
	}
	legacy := storage.LegacyConfigFiles()[0]
	os.MkdirAll(filepath.Dir(legacy), 0o755)
	os.WriteFile(legacy, []byte(legacyJSON), 0o644)
	ws, err := LoadFrom(t.TempDir())
	if err != nil || ws.Migrated == nil || ws.Migrated.From != legacy {
		t.Fatalf("%v %+v", err, ws.Migrated)
	}
	if _, err := os.Stat(ws.GlobalPath); err != nil {
		t.Fatal("new config should be written")
	}
	again, _ := LoadFrom(t.TempDir())
	if again.Migrated != nil {
		t.Fatal("migration must only happen once")
	}
	if _, err := os.Stat(legacy); err != nil {
		t.Fatal("the old file must be kept")
	}
}
