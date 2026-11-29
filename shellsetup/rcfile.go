package shellsetup

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var ErrUnsupported = errors.New("your shell is not supported for automatic setup")

type Target struct {
	Shell string
	File  string
}

func ShellName(shellEnv, goos string) string {
	if goos == "windows" && shellEnv == "" {
		return "powershell"
	}
	base := filepath.Base(shellEnv)
	base = strings.TrimSuffix(strings.ToLower(base), ".exe")
	switch base {
	case "bash", "zsh", "fish":
		return base
	case "pwsh", "powershell":
		return "powershell"
	}
	return ""
}

func Detect(home, shellEnv, goos string) (Target, error) {
	name := ShellName(shellEnv, goos)
	switch name {
	case "bash":
		file := filepath.Join(home, ".bashrc")
		if goos == "darwin" {
			file = filepath.Join(home, ".bash_profile")
		}
		return Target{Shell: name, File: file}, nil
	case "zsh":
		dir := os.Getenv("ZDOTDIR")
		if dir == "" {
			dir = home
		}
		return Target{Shell: name, File: filepath.Join(dir, ".zshrc")}, nil
	case "fish":
		dir := os.Getenv("XDG_CONFIG_HOME")
		if dir == "" {
			dir = filepath.Join(home, ".config")
		}
		return Target{Shell: name, File: filepath.Join(dir, "fish", "config.fish")}, nil
	case "powershell":
		if file := powershellProfile(); file != "" {
			return Target{Shell: name, File: file}, nil
		}
	}
	return Target{}, ErrUnsupported
}

var PowerShellProfile = func() string {
	for _, exe := range []string{"pwsh", "powershell"} {
		if _, err := exec.LookPath(exe); err != nil {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		out, err := exec.CommandContext(ctx, exe, "-NoProfile", "-NoLogo", "-Command", "$PROFILE").Output()
		cancel()
		if err == nil {
			if p := strings.TrimSpace(string(out)); p != "" {
				return p
			}
		}
	}
	return ""
}

func powershellProfile() string { return PowerShellProfile() }
