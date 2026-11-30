package testutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/shellsetup"
)

func Home(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	home := filepath.Join(root, "user")
	boost := filepath.Join(root, "boost")
	for _, d := range []string{home, boost} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("APPDATA", filepath.Join(home, "AppData"))
	t.Setenv("BOOST_HOME", boost)
	t.Setenv("BOOST_NO_UPDATE_CHECK", "1")
	t.Setenv("BOOST_NONINTERACTIVE", "1")
	t.Setenv("BOOST_YES", "")
	t.Setenv("HISTFILE", "")
	if sh := PosixShell(); sh != "" {
		t.Setenv("BOOST_SHELL", sh)
	}
	NoSystemShells(t)
	return boost
}

func NoSystemShells(t *testing.T) {
	t.Helper()
	oldProfiles, oldGitBash := shellsetup.PowerShellProfiles, shellsetup.GitBashInstalled
	t.Cleanup(func() { shellsetup.PowerShellProfiles, shellsetup.GitBashInstalled = oldProfiles, oldGitBash })
	shellsetup.PowerShellProfiles = func() []shellsetup.PowerShellInfo { return nil }
	shellsetup.GitBashInstalled = func() bool { return false }
}

func PosixShell() string {
	for _, p := range []string{"/bin/sh", "/usr/bin/sh"} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func NeedPosix(t *testing.T) {
	t.Helper()
	if PosixShell() == "" {
		t.Skip("needs a POSIX shell")
	}
}

func WriteConfig(t *testing.T, boostHome, yamlText string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(boostHome, "config.yaml"), []byte(yamlText), 0o644); err != nil {
		t.Fatal(err)
	}
}

func ReadFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
