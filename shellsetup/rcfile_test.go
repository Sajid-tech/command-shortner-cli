package shellsetup

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestShellName(t *testing.T) {
	cases := map[[2]string]string{
		{"/bin/bash", "linux"}:           "bash",
		{"/usr/bin/zsh", "darwin"}:       "zsh",
		{"/usr/local/bin/fish", "linux"}: "fish",
		{"", "windows"}:                  "powershell",
		{"/usr/bin/pwsh", "linux"}:       "powershell",
		{"/bin/tcsh", "linux"}:           "",
		{"", "linux"}:                    "",
	}
	for in, want := range cases {
		if got := ShellName(in[0], in[1]); got != want {
			t.Errorf("%v: %q", in, got)
		}
	}
}

func TestDetect(t *testing.T) {
	t.Setenv("ZDOTDIR", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	home := "/home/me"
	cases := []struct {
		shell, goos, file string
	}{
		{"/bin/bash", "linux", filepath.Join(home, ".bashrc")},
		{"/bin/bash", "darwin", filepath.Join(home, ".bash_profile")},
		{"/bin/zsh", "darwin", filepath.Join(home, ".zshrc")},
		{"/usr/bin/fish", "linux", filepath.Join(home, ".config", "fish", "config.fish")},
	}
	for _, c := range cases {
		got, err := Detect(home, c.shell, c.goos)
		if err != nil || got.File != c.file {
			t.Errorf("%s/%s: %+v %v", c.shell, c.goos, got, err)
		}
	}
	t.Setenv("ZDOTDIR", "/custom/zsh")
	if got, _ := Detect(home, "/bin/zsh", "linux"); got.File != filepath.Join("/custom/zsh", ".zshrc") {
		t.Fatal(got.File)
	}
	if _, err := Detect(home, "/bin/tcsh", "linux"); !errors.Is(err, ErrUnsupported) {
		t.Fatal(err)
	}
}

func TestDetectPowerShell(t *testing.T) {
	old := PowerShellProfile
	defer func() { PowerShellProfile = old }()
	PowerShellProfile = func() string { return `C:\Users\me\Documents\PowerShell\profile.ps1` }
	if got, err := Detect("C:/Users/me", "", "windows"); err != nil || got.Shell != "powershell" || got.File == "" {
		t.Fatal(got, err)
	}
	PowerShellProfile = func() string { return "" }
	if _, err := Detect("C:/Users/me", "", "windows"); err == nil {
		t.Fatal("no PowerShell found")
	}
}
