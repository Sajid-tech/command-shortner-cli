package storage

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSudoUser(t *testing.T) {
	old := Geteuid
	defer func() { Geteuid = old }()
	t.Setenv("SUDO_UID", "501")
	t.Setenv("SUDO_GID", "20")
	Geteuid = func() int { return 1000 }
	if _, _, ok := SudoUser(); ok {
		t.Fatal("not root, nothing to give back")
	}
	Geteuid = func() int { return 0 }
	if uid, gid, ok := SudoUser(); !ok || uid != 501 || gid != 20 {
		t.Fatal(uid, gid, ok)
	}
	t.Setenv("SUDO_UID", "")
	if _, _, ok := SudoUser(); ok {
		t.Fatal("plain root login, not sudo")
	}
	t.Setenv("SUDO_UID", "0")
	if _, _, ok := SudoUser(); ok {
		t.Fatal("sudo from root")
	}
}

func TestGiveBackIsANoOpWithoutSudo(t *testing.T) {
	t.Setenv("SUDO_UID", "")
	f := filepath.Join(t.TempDir(), "a", "b.json")
	if err := WriteFileAtomic(f, []byte("{}"), PrivateFile); err != nil {
		t.Fatal(err)
	}
	GiveBackToSudoUser(f)
	if runtime.GOOS == "windows" {
		return
	}
	if uid, ok := ownerOf(f); !ok || uid != os.Geteuid() {
		t.Fatal(uid, ok)
	}
	if _, ok := ownerOf(filepath.Join(t.TempDir(), "missing")); ok {
		t.Fatal("missing file has no owner")
	}
}
