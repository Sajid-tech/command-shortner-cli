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
	if !showWelcome(&first, nil, "3.0.0", welcomeOnce) || !strings.Contains(first.String(), "Installed") {
		t.Fatal(first.String())
	}
	if showWelcome(&second, nil, "3.0.0", welcomeOnce) || second.String() != "" {
		t.Fatal("must not repeat")
	}
	if storage.LoadState().LastSeenVersion != "3.0.0" {
		t.Fatal("version is remembered")
	}
	var forced ui.CaptureBuffer
	if !showWelcome(&forced, nil, "3.0.0", welcomeForce) {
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
	showWelcome(&out, nil, "3.0.0", welcomeOnce)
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
	showWelcome(&again, nil, "3.0.1", welcomeOnce)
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

func stubLatest(t *testing.T, latest string) {
	t.Helper()
	old := latestVersion
	t.Cleanup(func() { latestVersion = old })
	latestVersion = func(string) string { return latest }
	t.Setenv("BOOST_NO_UPDATE_CHECK", "")
}

func TestInstallWelcome(t *testing.T) {
	testutil.Home(t)
	st := storage.LoadState()
	if w := InstallWelcome(st, "3.0.0"); w.Kind != ui.WelcomeInstalled {
		t.Fatalf("first install: %+v", w)
	}
	st.LastSeenVersion = "3.0.0"
	if w := InstallWelcome(st, "3.0.0"); w.Kind != ui.WelcomeCurrent || w.Version != "3.0.0" {
		t.Fatalf("reinstall of the same version: %+v", w)
	}
	if w := InstallWelcome(st, "3.0.1"); w.Kind != ui.WelcomeUpdated || w.Previous != "3.0.0" {
		t.Fatalf("install of a newer version: %+v", w)
	}
}

func TestNewerRelease(t *testing.T) {
	testutil.Home(t)
	stubLatest(t, "3.2.0")
	if got := newerRelease("3.0.0"); got != "3.2.0" {
		t.Fatalf("newer: %q", got)
	}
	if got := newerRelease("3.2.0"); got != "" {
		t.Fatalf("same: %q", got)
	}
	if got := newerRelease("4.0.0"); got != "" {
		t.Fatalf("older on npm: %q", got)
	}
	if got := newerRelease("dev"); got != "" {
		t.Fatal("dev builds never check")
	}
	t.Setenv("BOOST_NO_UPDATE_CHECK", "1")
	if got := newerRelease("3.0.0"); got != "" {
		t.Fatal("respects BOOST_NO_UPDATE_CHECK")
	}
	stubLatest(t, "")
	if got := newerRelease("3.0.0"); got != "" {
		t.Fatal("offline")
	}
}

func TestInstallBannerShowsEveryTime(t *testing.T) {
	testutil.Home(t)
	t.Setenv("CI", "")
	t.Setenv("BOOST_NO_BANNER", "")
	stubLatest(t, "")
	oldOpen := openTerminal
	defer func() { openTerminal = oldOpen }()
	dir := t.TempDir()
	run := func(name, version string) string {
		file := filepath.Join(dir, name)
		openTerminal = func() (*os.File, error) { return os.Create(file) }
		cmd := NewWelcomeCmd(version)
		cmd.SetArgs([]string{"--tty", "--install"})
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		return ui.StripANSI(testutil.ReadFile(t, file))
	}
	first := run("first", "3.0.0")
	if !strings.Contains(first, "█▄▄") || !strings.Contains(first, "Installed") {
		t.Fatal("first install:\n" + first)
	}
	again := run("again", "3.0.0")
	if !strings.Contains(again, "█▄▄") || !strings.Contains(again, "Already installed") || !strings.Contains(again, "latest version") {
		t.Fatal("reinstall must show the banner too:\n" + again)
	}
	stubLatest(t, "3.1.0")
	behind := run("behind", "3.0.0")
	if !strings.Contains(behind, "3.1.0 is available") || !strings.Contains(behind, ui.UpdateCommand) {
		t.Fatal("reinstall of an old version shows the update:\n" + behind)
	}
	updated := run("updated", "3.1.0")
	if !strings.Contains(updated, "Updated 3.0.0 → 3.1.0") {
		t.Fatal("update:\n" + updated)
	}
}
