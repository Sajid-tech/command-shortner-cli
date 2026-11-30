package testutil

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHomeIsolatesEverything(t *testing.T) {
	boost := Home(t)
	for _, key := range []string{"HOME", "USERPROFILE", "XDG_CONFIG_HOME", "APPDATA", "BOOST_HOME"} {
		if os.Getenv(key) == "" {
			t.Errorf("%s not set", key)
		}
	}
	if os.Getenv("BOOST_HOME") != boost || os.Getenv("BOOST_NO_UPDATE_CHECK") != "1" {
		t.Fatal("boost home and no network")
	}
	if info, err := os.Stat(boost); err != nil || !info.IsDir() {
		t.Fatal("boost home exists")
	}
}

func TestFilesProjectAndRead(t *testing.T) {
	dir := Project(t, map[string]string{"a/b.txt": "hello", "c.yaml": "x: 1"})
	if ReadFile(t, filepath.Join(dir, "a", "b.txt")) != "hello" {
		t.Fatal("nested file")
	}
	wd, _ := os.Getwd()
	if resolved, _ := filepath.EvalSymlinks(dir); wd != dir && wd != resolved {
		t.Fatalf("Project changes into the dir: %s vs %s", wd, dir)
	}
	dst := t.TempDir()
	CopyDir(t, dir, dst)
	if ReadFile(t, filepath.Join(dst, "c.yaml")) != "x: 1" {
		t.Fatal("copy")
	}
}

func TestWriteConfigAndTestdata(t *testing.T) {
	boost := Home(t)
	WriteConfig(t, boost, "aliases: {}\n")
	if ReadFile(t, filepath.Join(boost, "config.yaml")) != "aliases: {}\n" {
		t.Fatal("config")
	}
	if _, err := os.Stat(Testdata(t, "history")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(RepoRoot(t), "go.mod")); err != nil {
		t.Fatal("repo root")
	}
}

func TestPosixShell(t *testing.T) {
	if sh := PosixShell(); sh != "" {
		if _, err := os.Stat(sh); err != nil {
			t.Fatal(sh)
		}
	}
}
