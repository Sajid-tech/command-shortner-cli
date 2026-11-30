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
	Path   string
	Args   []string
	Kind   Kind
	Legacy bool
	Auto   bool
}

func Detect(override string) Shell {
	if override != "" {
		return FromPath(override)
	}
	if v := os.Getenv("BOOST_SHELL"); v != "" {
		return FromPath(v)
	}
	if runtime.GOOS == "windows" {
		return windowsDefault(LookPath)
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
		return Shell{Path: p, Args: []string{"-NoProfile", "-NoLogo", "-Command"}, Kind: KindPowerShell, Legacy: base == "powershell"}
	case "fish":
		return Shell{Path: p, Args: []string{"-c"}, Kind: KindFish}
	case "zsh":
		return Shell{Path: p, Args: []string{"-o", "nonomatch", "-c"}, Kind: KindPosix}
	default:
		return Shell{Path: p, Args: []string{"-c"}, Kind: KindPosix}
	}
}

func windowsDefault(lookPath func(string) (string, error)) Shell {
	s := FromPath("powershell")
	if p, err := lookPath("pwsh"); err == nil {
		s = FromPath(p)
	}
	s.Auto = true
	return s
}

func (s Shell) For(command string) Shell {
	if s.Kind == KindPowerShell && s.Auto && CmdCanRun(command, LookPath) {
		return FromPath(CmdPath())
	}
	return s
}

func (s Shell) Script(command string) string {
	if s.Kind == KindPowerShell {
		return PowerShellScript(command, s.Legacy)
	}
	return command
}

func (s Shell) Command(ctx context.Context, command string) *exec.Cmd {
	s = s.For(command)
	command = s.Script(command)
	args := append(append([]string{}, s.Args...), command)
	var cmd *exec.Cmd
	if ctx == nil {
		cmd = exec.Command(s.Path, args...)
	} else {
		cmd = exec.CommandContext(ctx, s.Path, args...)
	}
	if s.Kind == KindCmd {
		setRawCommandLine(cmd, CmdLine(s.Path, s.Args, command))
	}
	return cmd
}

func CmdLine(path string, args []string, command string) string {
	exe := path
	if strings.ContainsAny(exe, " \t") {
		exe = `"` + exe + `"`
	}
	return exe + " " + strings.Join(args, " ") + ` "` + command + `"`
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
