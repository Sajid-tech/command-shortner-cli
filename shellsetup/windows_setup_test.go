package shellsetup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/storage"
)

func stubWindows(t *testing.T, profiles []PowerShellInfo, gitBash bool) {
	t.Helper()
	oldProfiles, oldGitBash := PowerShellProfiles, GitBashInstalled
	t.Cleanup(func() { PowerShellProfiles, GitBashInstalled = oldProfiles, oldGitBash })
	PowerShellProfiles = func() []PowerShellInfo { return profiles }
	GitBashInstalled = func() bool { return gitBash }
}

func TestDetectAllWindowsCoversEveryShell(t *testing.T) {
	home := t.TempDir()
	pwsh := filepath.Join(home, "Documents", "PowerShell", "Microsoft.PowerShell_profile.ps1")
	winps := filepath.Join(home, "Documents", "WindowsPowerShell", "Microsoft.PowerShell_profile.ps1")
	stubWindows(t, []PowerShellInfo{{Profile: pwsh, Policy: "RemoteSigned"}, {Profile: winps, Policy: "Restricted"}}, true)

	fromPowerShell, err := DetectAll(home, "", "windows")
	if err != nil || len(fromPowerShell) != 3 {
		t.Fatalf("%+v %v", fromPowerShell, err)
	}
	if fromPowerShell[0].File != pwsh || fromPowerShell[1].File != winps || fromPowerShell[2].Shell != "bash" {
		t.Fatalf("PowerShell 7, Windows PowerShell and Git Bash, in that order: %+v", fromPowerShell)
	}
	if fromPowerShell[0].Blocked || !fromPowerShell[1].Blocked {
		t.Fatalf("Restricted policy is reported: %+v", fromPowerShell)
	}

	fromGitBash, _ := DetectAll(home, "/usr/bin/bash", "windows")
	if fromGitBash[0].Shell != "bash" || len(fromGitBash) != 3 {
		t.Fatalf("Git Bash first when installing from Git Bash: %+v", fromGitBash)
	}

	stubWindows(t, nil, false)
	if _, err := DetectAll(home, "", "windows"); err == nil {
		t.Fatal("nothing to set up")
	}
}

func TestDetectAllOnlyTouchesCurrentShellElsewhere(t *testing.T) {
	stubWindows(t, []PowerShellInfo{{Profile: "/x/profile.ps1"}}, true)
	for _, goos := range []string{"linux", "darwin"} {
		got, err := DetectAll("/home/me", "/bin/zsh", goos)
		if err != nil || len(got) != 1 || got[0].Shell != "zsh" {
			t.Fatalf("%s: %+v %v", goos, got, err)
		}
	}
	got, _ := DetectAll("/home/me", "/usr/bin/pwsh", "linux")
	if len(got) != 1 || got[0].File != "/x/profile.ps1" {
		t.Fatalf("pwsh on linux: %+v", got)
	}
}

func TestGitBashUsesBashProfileWhenItIgnoresBashrc(t *testing.T) {
	home := t.TempDir()
	if got := bashFile(home, "windows"); got != filepath.Join(home, ".bashrc") {
		t.Fatal(got)
	}
	os.WriteFile(filepath.Join(home, ".bash_profile"), []byte("test -f ~/.bashrc && . ~/.bashrc\n"), 0o644)
	if got := bashFile(home, "windows"); got != filepath.Join(home, ".bashrc") {
		t.Fatal("profile that loads .bashrc:", got)
	}
	os.WriteFile(filepath.Join(home, ".bash_profile"), []byte("export A=1\n"), 0o644)
	if got := bashFile(home, "windows"); got != filepath.Join(home, ".bash_profile") {
		t.Fatal("Git Bash is a login shell and would never read .bashrc:", got)
	}
	if got := bashFile(home, "linux"); got != filepath.Join(home, ".bashrc") {
		t.Fatal(got)
	}
}

func TestPolicyBlocksProfiles(t *testing.T) {
	for policy, blocked := range map[string]bool{"Restricted": true, "AllSigned": true, " restricted\r": true, "RemoteSigned": false, "Bypass": false, "Unrestricted": false, "": false} {
		if PolicyBlocksProfiles(policy) != blocked {
			t.Errorf("%q", policy)
		}
	}
}

func TestParsePowerShellInfo(t *testing.T) {
	info, ok := ParsePowerShellInfo("C:\\Users\\me\\Documents\\PowerShell\\profile.ps1\r\nRestricted\r\n")
	if !ok || info.Profile != `C:\Users\me\Documents\PowerShell\profile.ps1` || info.Policy != "Restricted" {
		t.Fatalf("%+v", info)
	}
	if _, ok := ParsePowerShellInfo("\r\n"); ok {
		t.Fatal("empty")
	}
	if info, ok := ParsePowerShellInfo("p.ps1"); !ok || info.Policy != "" {
		t.Fatal(info)
	}
}

func TestGitBashNextTo(t *testing.T) {
	root := t.TempDir()
	git := filepath.Join(root, "Git", "cmd", "git.exe")
	os.MkdirAll(filepath.Dir(git), 0o755)
	if GitBashNextTo(git) {
		t.Fatal("no bash yet")
	}
	os.MkdirAll(filepath.Join(root, "Git", "bin"), 0o755)
	os.WriteFile(filepath.Join(root, "Git", "bin", "bash.exe"), nil, 0o755)
	if !GitBashNextTo(git) {
		t.Fatal("Git for Windows layout")
	}
	if !GitBashNextTo(filepath.Join(root, "Git", "mingw64", "bin", "git.exe")) {
		t.Fatal("mingw64 layout")
	}
}

func TestAutoSetsUpAllWindowsShells(t *testing.T) {
	home := setupHome(t)
	t.Setenv("SHELL", "")
	pwsh := filepath.Join(home, "Documents", "PowerShell", "profile.ps1")
	winps := filepath.Join(home, "Documents", "WindowsPowerShell", "profile.ps1")
	stubWindows(t, []PowerShellInfo{{Profile: pwsh, Policy: "RemoteSigned"}, {Profile: winps, Policy: "Restricted"}}, false)
	if runtimeGOOS() != "windows" {
		targets, _ := DetectAll(home, "", "windows")
		for _, target := range targets {
			Install(target)
		}
	} else {
		res := Auto(storage.LoadState())
		if res.Status != StatusAdded || len(res.Targets) != 2 || !res.Blocked() {
			t.Fatalf("%+v", res)
		}
	}
	for _, f := range []string{pwsh, winps} {
		if !strings.Contains(readOrEmpty(f), "boost shell powershell") {
			t.Fatalf("%s not set up", f)
		}
	}
	if (Result{Targets: []Target{{Blocked: false}}}).Blocked() {
		t.Fatal("not blocked")
	}
}

func TestNewBashProfileKeepsLoadingProfile(t *testing.T) {
	for _, goos := range []string{"darwin", "windows"} {
		home := t.TempDir()
		os.WriteFile(filepath.Join(home, ".profile"), []byte("export FROM_PROFILE=1\n"), 0o644)
		target := bashTarget(home, goos)
		if goos == "windows" {
			os.WriteFile(filepath.Join(home, ".bash_profile"), []byte(""), 0o644)
			target = bashTarget(home, goos)
			if target.Prelude != "" {
				t.Fatal("existing .bash_profile is never given a prelude")
			}
			continue
		}
		if filepath.Base(target.File) != ".bash_profile" || target.Prelude != "[ -f ~/.profile ] && . ~/.profile\n" {
			t.Fatalf("%s: %+v", goos, target)
		}
		if _, err := Install(target); err != nil {
			t.Fatal(err)
		}
		text := readOrEmpty(target.File)
		if !strings.HasPrefix(text, "[ -f ~/.profile ] && . ~/.profile\n") || !strings.Contains(text, "boost shell bash") {
			t.Fatalf("creating .bash_profile must not stop bash from reading .profile:\n%s", text)
		}
	}
	home := t.TempDir()
	os.WriteFile(filepath.Join(home, ".bash_login"), []byte("x\n"), 0o644)
	os.WriteFile(filepath.Join(home, ".profile"), []byte("y\n"), 0o644)
	if got := bashTarget(home, "darwin").Prelude; !strings.Contains(got, ".bash_login") {
		t.Fatal("bash reads .bash_login before .profile:", got)
	}
	if got := bashTarget(t.TempDir(), "darwin").Prelude; got != "" {
		t.Fatal("nothing to keep:", got)
	}
	if got := bashTarget(home, "linux").Prelude; got != "" {
		t.Fatal("linux uses .bashrc:", got)
	}
}
