package root

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/testutil"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

func TestWelcomeFor(t *testing.T) {
	testutil.Home(t)
	st := storage.LoadState()
	if _, ok := WelcomeFor(st, "dev"); ok {
		t.Fatal("dev builds never show the banner")
	}
	if w, ok := WelcomeFor(st, "3.0.0"); !ok || w.Kind != ui.WelcomeInstalled {
		t.Fatalf("fresh install: %+v", w)
	}
	st.LastSeenVersion = "3.0.0"
	if _, ok := WelcomeFor(st, "3.0.0"); ok {
		t.Fatal("same version shows nothing")
	}
	if w, ok := WelcomeFor(st, "3.1.0"); !ok || w.Kind != ui.WelcomeUpdated || w.Previous != "3.0.0" {
		t.Fatalf("update: %+v", w)
	}
}

func TestWelcomeForExistingUsers(t *testing.T) {
	testutil.Home(t)
	st := storage.LoadState()
	testutil.WriteConfig(t, os.Getenv("BOOST_HOME"), "aliases: {}\n")
	if w, _ := WelcomeFor(st, "3.0.0"); w.Kind != ui.WelcomeUpdated || w.Previous != "" {
		t.Fatalf("existing config means an update: %+v", w)
	}
	if runtime.GOOS != "linux" {
		return
	}
	legacy := storage.LegacyConfigFiles()[0]
	os.MkdirAll(filepath.Dir(legacy), 0o755)
	os.WriteFile(legacy, []byte("{}"), 0o644)
	if w, _ := WelcomeFor(st, "3.0.0"); w.Kind != ui.WelcomeUpdated || w.Previous != "2.x" {
		t.Fatalf("v2 users see an update from 2.x: %+v", w)
	}
}

func TestShowWelcomeOncePerVersion(t *testing.T) {
	testutil.Home(t)
	var first, second ui.CaptureBuffer
	if !showWelcome(&first, nil, "3.0.0", false) || !strings.Contains(first.String(), "Installed") {
		t.Fatal(first.String())
	}
	if showWelcome(&second, nil, "3.0.0", false) || second.String() != "" {
		t.Fatal("must not repeat")
	}
	if storage.LoadState().LastSeenVersion != "3.0.0" {
		t.Fatal("version is remembered")
	}
	var forced ui.CaptureBuffer
	if !showWelcome(&forced, nil, "3.0.0", true) {
		t.Fatal("--force shows it again")
	}
}

func TestFirstRunWelcomeRules(t *testing.T) {
	testutil.Home(t)
	t.Setenv("CI", "")
	oldInteractive := interactive
	defer func() { interactive = oldInteractive }()
	interactive = func() bool { return true }
	out, _, restore := ui.Capture()
	maybeFirstRunWelcome("3.0.0", []string{"mcp"})
	maybeFirstRunWelcome("3.0.0", []string{"__has", "x"})
	maybeFirstRunWelcome("3.0.0", []string{"--version"})
	if out.String() != "" {
		restore()
		t.Fatal("quiet commands never show the banner")
	}
	t.Setenv("BOOST_NO_BANNER", "1")
	maybeFirstRunWelcome("3.0.0", []string{"list"})
	if out.String() != "" {
		restore()
		t.Fatal("BOOST_NO_BANNER turns it off")
	}
	if storage.LoadState().LastSeenVersion != "3.0.0" {
		restore()
		t.Fatal("with the banner off, the version is still marked as seen")
	}
	t.Setenv("BOOST_NO_BANNER", "")
	maybeFirstRunWelcome("3.0.1", []string{"list"})
	restore()
	if !strings.Contains(out.String(), "Updated 3.0.0 → 3.0.1") {
		t.Fatal("the next update shows the banner:\n" + out.String())
	}
}

func TestWelcomeSetsUpShell(t *testing.T) {
	testutil.Home(t)
	t.Setenv("SHELL", "/bin/bash")
	t.Setenv("CI", "")
	t.Setenv("BOOST_NO_SHELL_SETUP", "")
	var out ui.CaptureBuffer
	showWelcome(&out, nil, "3.0.0", false)
	if runtime.GOOS == "windows" {
		return
	}
	if !strings.Contains(out.String(), "You can now type aliases directly") {
		t.Fatal(out.String())
	}
	home, _ := os.UserHomeDir()
	rc := filepath.Join(home, ".bashrc")
	if runtime.GOOS == "darwin" {
		rc = filepath.Join(home, ".bash_profile")
	}
	data, _ := os.ReadFile(rc)
	if !strings.Contains(string(data), `eval "$(boost shell bash)"`) {
		t.Fatal("install adds the shell line by default")
	}
	var again ui.CaptureBuffer
	showWelcome(&again, nil, "3.0.1", false)
	if !strings.Contains(again.String(), "works like") || strings.Contains(again.String(), "Open a new terminal") {
		t.Fatal("on update, an existing setup is just mentioned:\n" + again.String())
	}
}

func TestWelcomeWithoutTerminalStillSetsUpShell(t *testing.T) {
	testutil.Home(t)
	t.Setenv("SHELL", "/bin/bash")
	t.Setenv("CI", "")
	oldOpen := openTerminal
	defer func() { openTerminal = oldOpen }()
	openTerminal = func() (*os.File, error) { return nil, errors.New("no terminal") }
	cmd := NewWelcomeCmd("3.0.0")
	cmd.SetArgs([]string{"--tty"})
	cmd.Execute()
	if runtime.GOOS != "windows" && storage.LoadState().ShellSetup != "done" {
		t.Fatal("shell setup must not depend on the banner")
	}
}

func TestWelcomeCommandTTY(t *testing.T) {
	testutil.Home(t)
	t.Setenv("CI", "")
	t.Setenv("BOOST_NO_BANNER", "")
	oldOpen := openTerminal
	defer func() { openTerminal = oldOpen }()
	openTerminal = func() (*os.File, error) { return nil, errors.New("no terminal") }
	cmd := NewWelcomeCmd("3.0.0")
	cmd.SetArgs([]string{"--tty"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if storage.LoadState().LastSeenVersion != "" {
		t.Fatal("without a terminal nothing is shown, so the first run shows it instead")
	}
	file := filepath.Join(t.TempDir(), "tty")
	openTerminal = func() (*os.File, error) { return os.Create(file) }
	cmd = NewWelcomeCmd("3.0.0")
	cmd.SetArgs([]string{"--tty"})
	cmd.Execute()
	data, _ := os.ReadFile(file)
	if !strings.Contains(ui.StripANSI(string(data)), "made by Sajid Hussain") || storage.LoadState().LastSeenVersion != "3.0.0" {
		t.Fatal(string(data))
	}
}
