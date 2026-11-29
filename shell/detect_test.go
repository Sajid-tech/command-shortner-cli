package shell

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

func TestFromPath(t *testing.T) {
	cases := map[string]Kind{"/bin/bash": KindPosix, "/usr/bin/zsh": KindPosix, "/usr/bin/fish": KindFish, "pwsh": KindPowerShell, `C:\Windows\System32\cmd.exe`: KindCmd, "PowerShell.exe": KindPowerShell}
	for p, k := range cases {
		if got := FromPath(p); got.Kind != k {
			t.Errorf("%s: %s", p, got.Kind)
		}
	}
	if FromPath("cmd").Args[len(FromPath("cmd").Args)-1] != "/c" {
		t.Fatal("cmd args")
	}
}

func TestDetectOverrides(t *testing.T) {
	t.Setenv("BOOST_SHELL", "/usr/bin/fish")
	if Detect("").Kind != KindFish {
		t.Fatal("BOOST_SHELL")
	}
	if Detect("/bin/bash").Path != "/bin/bash" {
		t.Fatal("setting wins")
	}
	t.Setenv("BOOST_SHELL", "")
	if runtime.GOOS != "windows" {
		t.Setenv("SHELL", "")
		if Detect("").Path != "/bin/sh" {
			t.Fatal("fallback")
		}
	}
}

func TestCommandRuns(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("posix")
	}
	out, err := FromPath("/bin/sh").Command(context.Background(), "echo hello world").Output()
	if err != nil || strings.TrimSpace(string(out)) != "hello world" {
		t.Fatalf("%q %v", out, err)
	}
	if ExitCode(nil) != 0 || ExitCode(errors.New("x")) != 127 {
		t.Fatal("exit codes")
	}
	err = FromPath("/bin/sh").Command(context.Background(), "exit 7").Run()
	if ExitCode(err) != 7 {
		t.Fatal(ExitCode(err))
	}
	var ee *exec.ExitError
	if !errors.As(err, &ee) {
		t.Fatal("exit error type")
	}
}
