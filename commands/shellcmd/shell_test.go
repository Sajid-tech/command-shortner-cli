package shellcmd_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/commands/shellcmd"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestShellScripts(t *testing.T) {
	setup(t, "")
	cases := map[string][]string{
		"bash":       {"PROMPT_COMMAND", "complete -o default -F __start_boost boost"},
		"zsh":        {"add-zsh-hook", "#compdef boost"},
		"fish":       {"fish_preexec", "complete -c boost"},
		"powershell": {"Set-PSReadLineOption", "Register-ArgumentCompleter"},
	}
	for shell, wants := range cases {
		r := cli.MustRun(t, "shell", shell)
		for _, w := range wants {
			if !strings.Contains(r.Out, w) {
				t.Errorf("%s output missing %q", shell, w)
			}
		}
		if r.Err != "" {
			t.Errorf("%s: shell setup must print nothing on stderr: %q", shell, r.Err)
		}
	}
	if r := cli.Run(t, "shell", "tcsh"); r.Code == 0 {
		t.Fatal("unsupported shell")
	}
	t.Setenv("SHELL", "/usr/bin/zsh")
	if r := cli.MustRun(t, "shell"); !strings.Contains(r.Out, "add-zsh-hook") {
		t.Fatal("detects the shell")
	}
}

func TestShellInstallAndUninstall(t *testing.T) {
	setup(t, "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/bash")
	t.Setenv("CI", "")
	t.Setenv("BOOST_NO_SHELL_SETUP", "")
	rc := filepath.Join(home, ".bashrc")
	if runtime.GOOS == "darwin" {
		rc = filepath.Join(home, ".bash_profile")
	}
	if r := cli.MustRun(t, "shell", "--install"); !strings.Contains(r.Out, "Open a new terminal") {
		t.Fatal(r.All())
	}
	if r := cli.MustRun(t, "shell", "--install"); !strings.Contains(r.Out, "Already set up") {
		t.Fatal(r.All())
	}
	data, _ := os.ReadFile(rc)
	if !strings.Contains(string(data), "boost shell bash") {
		t.Fatal(string(data))
	}
	if r := cli.MustRun(t, "shell", "--uninstall"); !strings.Contains(r.Out, "Removed the boost line") {
		t.Fatal(r.All())
	}
	data, _ = os.ReadFile(rc)
	if strings.Contains(string(data), "boost shell") {
		t.Fatal(string(data))
	}
	if r := cli.Run(t, "shell", "--install", "--uninstall"); r.Code == 0 {
		t.Fatal("both flags")
	}
}

func TestZshCompdefIsGuarded(t *testing.T) {
	setup(t, "")
	r := cli.MustRun(t, "shell", "zsh")
	if strings.Contains(r.Out, "\ncompdef _boost boost\n") {
		t.Fatal("plain zsh on macOS has no compinit, so a bare compdef prints an error in every new terminal")
	}
	if !strings.Contains(r.Out, "(( ${+functions[compdef]} )) && compdef _boost boost") || !strings.Contains(r.Out, "compinit -i") {
		t.Fatal(r.Out)
	}
	if got := shellcmd.GuardZshCompdef("a\ncompdef _x x\nb", "x"); !strings.Contains(got, "&& compdef _x x\nb") {
		t.Fatal(got)
	}
}
