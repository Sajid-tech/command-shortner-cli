package shell

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

type Kind string

const (
	KindPosix      Kind = "posix"
	KindFish       Kind = "fish"
	KindPowerShell Kind = "powershell"
	KindCmd        Kind = "cmd"
)

type Shell struct {
	Path string
	Args []string
	Kind Kind
}

func Detect(override string) Shell {
	if override != "" {
		return FromPath(override)
	}
	if v := os.Getenv("BOOST_SHELL"); v != "" {
		return FromPath(v)
	}
	if runtime.GOOS == "windows" {
		if p, err := exec.LookPath("pwsh"); err == nil {
			return FromPath(p)
		}
		return FromPath("powershell")
	}
	if sh := os.Getenv("SHELL"); sh != "" {
		return FromPath(sh)
	}
	return FromPath("/bin/sh")
}

func FromPath(p string) Shell {
	base := p
	if i := strings.LastIndexAny(base, `/\`); i >= 0 {
		base = base[i+1:]
	}
	base = strings.TrimSuffix(strings.ToLower(base), ".exe")
	switch base {
	case "cmd":
		return Shell{Path: p, Args: []string{"/d", "/s", "/c"}, Kind: KindCmd}
	case "powershell", "pwsh":
		return Shell{Path: p, Args: []string{"-NoProfile", "-NoLogo", "-Command"}, Kind: KindPowerShell}
	case "fish":
		return Shell{Path: p, Args: []string{"-c"}, Kind: KindFish}
	default:
		return Shell{Path: p, Args: []string{"-c"}, Kind: KindPosix}
	}
}

func (s Shell) Command(ctx context.Context, command string) *exec.Cmd {
	args := append(append([]string{}, s.Args...), command)
	if ctx == nil {
		return exec.Command(s.Path, args...)
	}
	return exec.CommandContext(ctx, s.Path, args...)
}

func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		if code := ee.ExitCode(); code >= 0 {
			return code
		}
		return 130
	}
	return 127
}
