package e2e

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func newNativeEnv(t *testing.T) *env {
	t.Helper()
	root := t.TempDir()
	e := &env{t: t, home: filepath.Join(root, "boost"), dir: filepath.Join(root, "work")}
	userHome := filepath.Join(root, "user")
	for _, d := range []string{e.home, e.dir, userHome} {
		os.MkdirAll(d, 0o755)
	}
	drop := map[string]bool{"CI": true, "HOME": true, "USERPROFILE": true, "APPDATA": true, "XDG_CONFIG_HOME": true, "SHELL": true, "TERM": true, "NO_COLOR": true}
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if drop[strings.ToUpper(k)] || strings.HasPrefix(strings.ToUpper(k), "BOOST_") {
			continue
		}
		e.vars = append(e.vars, kv)
	}
	e.vars = append(e.vars,
		"HOME="+userHome, "USERPROFILE="+userHome, "APPDATA="+filepath.Join(userHome, "AppData"),
		"XDG_CONFIG_HOME="+filepath.Join(userHome, ".config"), "BOOST_HOME="+e.home,
		"BOOST_NO_UPDATE_CHECK=1", "BOOST_NO_SHELL_SETUP=1", "TERM=dumb", "NO_COLOR=1",
	)
	if runtime.GOOS != "windows" {
		e.vars = append(e.vars, "SHELL=/bin/sh")
	}
	return e
}

func TestNativeShellChains(t *testing.T) {
	e := newNativeEnv(t)
	bin := binary
	if strings.ContainsAny(bin, " '\"") {
		t.Skip("temp path has spaces")
	}
	e.ok("add", "twice", bin+" --version && "+bin+" --version")
	e.ok("add", "stops", bin+" __has nope && "+bin+" --version")
	e.ok("add", "rescue", bin+" __has nope || "+bin+" --version")
	e.ok("add", "fails", bin+" __has nope")
	e.ok("add", "dt", "date && echo done")
	e.ok("add", "say", `echo "hello world"`)

	if r := e.run("twice"); r.code != 0 || strings.Count(r.out, "boost 9.9.9-e2e") != 2 {
		t.Fatalf("&& runs both: %d\n%s", r.code, r.all())
	}
	if r := e.run("stops"); r.code != 1 || strings.Contains(r.out, "boost 9.9.9-e2e") {
		t.Fatalf("&& stops at the first failure and keeps its exit code: %d\n%s", r.code, r.all())
	}
	if r := e.run("rescue"); r.code != 0 || !strings.Contains(r.out, "boost 9.9.9-e2e") {
		t.Fatalf("|| runs on failure: %d\n%s", r.code, r.all())
	}
	if r := e.run("fails"); r.code != 1 {
		t.Fatalf("exit code is passed through: %d\n%s", r.code, r.all())
	}
	if r := e.run("dt"); r.code != 0 || !strings.Contains(r.out, "done") || strings.Contains(r.all(), "not a valid statement separator") {
		t.Fatalf("date && echo: %d\n%s", r.code, r.all())
	}
	if r := e.run("say"); r.code != 0 || !strings.Contains(r.out, "hello world") {
		t.Fatalf("quotes: %d\n%s", r.code, r.all())
	}
}

func TestWindowsPowerShell51Chains(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows PowerShell 5.1 only exists on Windows")
	}
	e := newNativeEnv(t)
	e.set("BOOST_SHELL=powershell")
	e.ok("add", "gu", "cmd /c exit 0 && Write-Output pulled && Write-Output popped")
	e.ok("add", "bad", "cmd /c exit 3 && Write-Output never")
	if r := e.run("gu"); r.code != 0 || !strings.Contains(r.out, "pulled") || !strings.Contains(r.out, "popped") {
		t.Fatalf("&& in Windows PowerShell 5.1: %d\n%s", r.code, r.all())
	}
	if r := e.run("bad"); r.code != 3 || strings.Contains(r.out, "never") {
		t.Fatalf("exit code: %d\n%s", r.code, r.all())
	}
}

func TestInstallBannerEveryInstall(t *testing.T) {
	e := newNativeEnv(t)
	first := e.ok("__welcome", "--install")
	expect(t, first.out, "█▄▄ █▀█ █▀█ █▀ ▀█▀", "boost 9.9.9-e2e", "Installed")
	again := e.ok("__welcome", "--install")
	expect(t, again.out, "█▄▄ █▀█ █▀█ █▀ ▀█▀", "Already installed")
	if quiet := e.ok("--version"); strings.Contains(quiet.out, "█") {
		t.Fatal("--version never prints the banner")
	}
}
