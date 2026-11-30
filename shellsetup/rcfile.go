package shellsetup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var ErrUnsupported = errors.New("your shell is not supported for automatic setup")

type Target struct {
	Shell   string
	File    string
	Blocked bool
	Prelude string
}

type PowerShellInfo struct {
	Profile string
	Policy  string
}

func ShellName(shellEnv, goos string) string {
	if goos == "windows" && shellEnv == "" {
		return "powershell"
	}
	base := filepath.Base(strings.ReplaceAll(shellEnv, `\`, "/"))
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
	all, err := DetectAll(home, shellEnv, goos)
	if err != nil {
		return Target{}, err
	}
	return all[0], nil
}

func DetectAll(home, shellEnv, goos string) ([]Target, error) {
	name := ShellName(shellEnv, goos)
	var out []Target
	add := func(t Target) {
		for _, existing := range out {
			if strings.EqualFold(existing.File, t.File) {
				return
			}
		}
		out = append(out, t)
	}
	addPowerShell := func() {
		for _, p := range PowerShellProfiles() {
			add(Target{Shell: "powershell", File: p.Profile, Blocked: PolicyBlocksProfiles(p.Policy)})
		}
	}
	switch name {
	case "bash":
		add(bashTarget(home, goos))
	case "zsh":
		dir := os.Getenv("ZDOTDIR")
		if dir == "" {
			dir = home
		}
		add(Target{Shell: name, File: filepath.Join(dir, ".zshrc")})
	case "fish":
		dir := os.Getenv("XDG_CONFIG_HOME")
		if dir == "" {
			dir = filepath.Join(home, ".config")
		}
		add(Target{Shell: name, File: filepath.Join(dir, "fish", "config.fish")})
	case "powershell":
		addPowerShell()
	}
	if goos == "windows" {
		addPowerShell()
		if GitBashInstalled() {
			add(bashTarget(home, goos))
		}
	}
	if len(out) == 0 {
		return nil, ErrUnsupported
	}
	return out, nil
}

func bashTarget(home, goos string) Target {
	file := bashFile(home, goos)
	t := Target{Shell: "bash", File: file}
	if filepath.Base(file) != ".bash_profile" {
		return t
	}
	if _, err := os.Stat(file); err == nil {
		return t
	}
	for _, name := range []string{".bash_login", ".profile"} {
		if _, err := os.Stat(filepath.Join(home, name)); err == nil {
			t.Prelude = fmt.Sprintf("[ -f ~/%s ] && . ~/%s\n", name, name)
			break
		}
	}
	return t
}

func bashFile(home, goos string) string {
	switch goos {
	case "darwin":
		return filepath.Join(home, ".bash_profile")
	case "windows":
		profile := filepath.Join(home, ".bash_profile")
		if data, err := os.ReadFile(profile); err == nil && !strings.Contains(string(data), ".bashrc") {
			return profile
		}
	}
	return filepath.Join(home, ".bashrc")
}

func PolicyBlocksProfiles(policy string) bool {
	switch strings.ToLower(strings.TrimSpace(policy)) {
	case "restricted", "allsigned":
		return true
	}
	return false
}

func ParsePowerShellInfo(output string) (PowerShellInfo, bool) {
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) == 0 {
		return PowerShellInfo{}, false
	}
	info := PowerShellInfo{Profile: lines[0]}
	if len(lines) > 1 {
		info.Policy = lines[1]
	}
	return info, true
}

var PowerShellProfiles = func() []PowerShellInfo {
	var out []PowerShellInfo
	for _, exe := range []string{"pwsh", "powershell"} {
		if _, err := exec.LookPath(exe); err != nil {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		raw, err := exec.CommandContext(ctx, exe, "-NoProfile", "-NoLogo", "-Command", "$PROFILE; Get-ExecutionPolicy").Output()
		cancel()
		if err != nil {
			continue
		}
		if info, ok := ParsePowerShellInfo(string(raw)); ok {
			out = append(out, info)
		}
	}
	return out
}

var GitBashInstalled = func() bool {
	git, err := exec.LookPath("git")
	if err != nil {
		return false
	}
	return GitBashNextTo(git)
}

func GitBashNextTo(git string) bool {
	dir := filepath.Dir(git)
	for i := 0; i < 3; i++ {
		dir = filepath.Dir(dir)
		for _, rel := range []string{filepath.Join("bin", "bash.exe"), filepath.Join("usr", "bin", "bash.exe")} {
			if _, err := os.Stat(filepath.Join(dir, rel)); err == nil {
				return true
			}
		}
	}
	return false
}
