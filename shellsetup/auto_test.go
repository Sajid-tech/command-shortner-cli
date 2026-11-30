package shellsetup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/storage"
)

func setupHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("BOOST_HOME", filepath.Join(home, "boost"))
	t.Setenv("SHELL", "/bin/bash")
	t.Setenv("ZDOTDIR", "")
	t.Setenv("CI", "")
	t.Setenv("BOOST_NO_SHELL_SETUP", "")
	t.Setenv("SUDO_USER", "")
	stubWindows(t, nil, false)
	return home
}

func rcFile(t *testing.T, home string) string {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", "")
	target, err := Detect(home, "/bin/bash", runtimeGOOS())
	if err != nil {
		t.Skip("bash setup not available on this OS")
	}
	return target.File
}

func TestAutoAddsOnceAndRemembers(t *testing.T) {
	home := setupHome(t)
	st := storage.LoadState()
	res := Auto(st)
	if res.Status != StatusAdded || !res.Ready() {
		t.Fatalf("%+v", res)
	}
	if storage.LoadState().ShellSetup != stateDone {
		t.Fatal("state is saved")
	}
	if again := Auto(storage.LoadState()); again.Status != StatusAlreadySet {
		t.Fatalf("%+v", again)
	}
	if strings.Count(readOrEmpty(rcFile(t, home)), markerStart) != 1 {
		t.Fatal("one block only")
	}
}

func TestAutoReAddsAfterManualDelete(t *testing.T) {
	home := setupHome(t)
	Auto(storage.LoadState())
	os.WriteFile(rcFile(t, home), []byte("export A=1\n"), 0o644)
	if res := Auto(storage.LoadState()); res.Status != StatusAdded {
		t.Fatalf("an update adds it back if it is missing: %+v", res)
	}
}

func TestAutoRespectsTurnOff(t *testing.T) {
	home := setupHome(t)
	st := storage.LoadState()
	Auto(st)
	file, removed, err := TurnOff(st)
	if err != nil || !removed || file != rcFile(t, home) {
		t.Fatal(file, removed, err)
	}
	if res := Auto(storage.LoadState()); res.Status != StatusOff {
		t.Fatalf("after --uninstall, updates must not add it back: %+v", res)
	}
	if strings.Contains(readOrEmpty(file), markerStart) {
		t.Fatal("line removed")
	}
	if res := TurnOn(storage.LoadState()); res.Status != StatusAdded {
		t.Fatalf("--install turns it back on: %+v", res)
	}
}

func TestAutoSkips(t *testing.T) {
	setupHome(t)
	t.Setenv("BOOST_NO_SHELL_SETUP", "1")
	if res := Auto(storage.LoadState()); res.Status != StatusSkipped {
		t.Fatal(res)
	}
	t.Setenv("BOOST_NO_SHELL_SETUP", "")
	t.Setenv("CI", "true")
	if res := Auto(storage.LoadState()); res.Status != StatusSkipped {
		t.Fatal(res)
	}
	t.Setenv("CI", "")
	old := Geteuid
	defer func() { Geteuid = old }()
	Geteuid = func() int { return 0 }
	t.Setenv("SUDO_USER", "me")
	if res := Auto(storage.LoadState()); res.Status != StatusSkipped {
		t.Fatal("never edit root's files under sudo")
	}
	t.Setenv("SUDO_USER", "")
	Geteuid = old
	t.Setenv("SHELL", "/bin/tcsh")
	if res := Auto(storage.LoadState()); res.Status != StatusUnsupported && res.Status != StatusAdded {
		t.Fatal(res)
	}
}

func readOrEmpty(p string) string {
	data, _ := os.ReadFile(p)
	return string(data)
}
