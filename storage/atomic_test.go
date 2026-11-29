package storage

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWriteFileAtomic(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "sub", "f.txt")
	if err := WriteFileAtomic(p, []byte("one"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteFileAtomic(p, []byte("two"), 0o600); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(p)
	if string(data) != "two" {
		t.Fatal(string(data))
	}
	entries, _ := os.ReadDir(filepath.Dir(p))
	if len(entries) != 1 {
		t.Fatalf("temp files left behind: %v", entries)
	}
}

func TestPaths(t *testing.T) {
	t.Setenv("BOOST_HOME", "/tmp/x")
	if ConfigFile() != filepath.Join("/tmp/x", "config.yaml") || HistoryFile() != filepath.Join("/tmp/x", "history.jsonl") {
		t.Fatal("paths")
	}
	home, _ := os.UserHomeDir()
	if ExpandHome("~/a") != filepath.Join(home, "a") || ExpandHome("/abs") != "/abs" {
		t.Fatal("ExpandHome")
	}
	if len(LegacyConfigFiles()) == 0 && os.Getenv("APPDATA") != "" {
		t.Fatal("legacy paths")
	}
}

func TestPrivateFilesAreOwnerOnly(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix permissions")
	}
	t.Setenv("BOOST_HOME", filepath.Join(t.TempDir(), "boost"))
	st := LoadState()
	st.Save()
	AppendHistory(HistoryEntry{Name: "x"})
	for _, p := range []string{StateFile(), HistoryFile()} {
		info, err := os.Stat(p)
		if err != nil || info.Mode().Perm() != PrivateFile {
			t.Errorf("%s: %v %v", p, info.Mode().Perm(), err)
		}
	}
	if info, _ := os.Stat(Home()); info.Mode().Perm() != PrivateDir {
		t.Errorf("home dir: %v", info.Mode().Perm())
	}
	shared := filepath.Join(t.TempDir(), ".boost.yaml")
	if FileModeFor(shared) != SharedFile || FileModeFor(StateFile()) != PrivateFile {
		t.Fatal("project files stay shareable")
	}
	f, err := CreatePrivate(filepath.Join(Home(), "logs", "a.log"))
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	info, _ := os.Stat(filepath.Join(Home(), "logs", "a.log"))
	if info.Mode().Perm() != PrivateFile {
		t.Fatal("log files")
	}
}
