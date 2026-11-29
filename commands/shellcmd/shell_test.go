package shellcmd_test

import (
	"strings"
	"testing"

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
