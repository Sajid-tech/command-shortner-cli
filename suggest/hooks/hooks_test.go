package hooks

import (
	"strings"
	"testing"
)

func TestScripts(t *testing.T) {
	cases := map[string][]string{
		"bash":       {"PROMPT_COMMAND", "__boost_record", "'/tmp/my logs/commands.log'"},
		"zsh":        {"add-zsh-hook preexec __boost_record", "EPOCHSECONDS", "'/tmp/my logs/commands.log'"},
		"fish":       {"--on-event fish_preexec", "'/tmp/my logs/commands.log'"},
		"powershell": {"Set-PSReadLineOption", "-LiteralPath '/tmp/my logs/commands.log'"},
		"pwsh":       {"AddToHistoryHandler"},
	}
	for shell, wants := range cases {
		s, err := Script(shell, "/tmp/my logs/commands.log")
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range wants {
			if !strings.Contains(s, w) {
				t.Errorf("%s script missing %q:\n%s", shell, w, s)
			}
		}
	}
	if _, err := Script("tcsh", "x"); err == nil {
		t.Fatal("unsupported shell")
	}
}

func TestQuotesAreEscaped(t *testing.T) {
	s, _ := Script("zsh", "/tmp/it's/log")
	if !strings.Contains(s, `'/tmp/it'\''s/log'`) {
		t.Fatal(s)
	}
	p, _ := Script("powershell", `C:\Users\it's\log`)
	if !strings.Contains(p, `'C:\Users\it''s\log'`) {
		t.Fatal(p)
	}
}

func TestDirectRunHandlers(t *testing.T) {
	cases := map[string][]string{
		"bash":       {"command_not_found_handle()", "boost __has", "boost __run", "__boost_prev_cnf", "return 127"},
		"zsh":        {"command_not_found_handler()", "boost __has", "boost __run", "__boost_prev_cnf", "return 127"},
		"fish":       {"function fish_command_not_found", "boost __has", "boost __run", "__boost_prev_cnf"},
		"powershell": {"CommandNotFoundAction", "$global:__boostExe __has", "$global:__boostExe __run", "__boostPrevCnf"},
	}
	for shell, wants := range cases {
		s, _ := Script(shell, "/tmp/log")
		for _, w := range wants {
			if !strings.Contains(s, w) {
				t.Errorf("%s script missing %q", shell, w)
			}
		}
	}
}

func TestPowerShellCallsBoostExeDirectly(t *testing.T) {
	old := Executable
	defer func() { Executable = old }()
	Executable = func() string { return `C:\Users\it's\npm\node_modules\command-shortner-win32-x64\bin\boost.exe` }
	s, _ := Script("powershell", "log")
	if !strings.Contains(s, `$global:__boostExe = 'C:\Users\it''s\npm\node_modules\command-shortner-win32-x64\bin\boost.exe'`) {
		t.Fatal("the hook skips the node wrapper and calls boost.exe:\n" + s)
	}
	if !strings.Contains(s, "$global:__boostExe = 'boost'") {
		t.Fatal("falls back to boost on PATH if the exe moved")
	}
	Executable = func() string { return "/tmp/go-build/hooks.test" }
	if BoostExecutable() != "boost" {
		t.Fatal("only a real boost binary is embedded")
	}
	Executable = func() string { return "" }
	if BoostExecutable() != "boost" {
		t.Fatal("unknown executable")
	}
}

func TestBashFallbackForOldBash(t *testing.T) {
	s, _ := Script("bash", "log")
	if !strings.Contains(s, `BASH_VERSINFO[0]:-0}" -lt 4`) || !strings.Contains(s, "boost __functions bash") {
		t.Fatal("bash 3 (macOS default) has no command_not_found_handle, so aliases become functions")
	}
}

func TestFunctions(t *testing.T) {
	out, err := Functions("bash", []string{"deploy", "git-update", "bad name", "x;rm", "9lives", "_ok"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`type deploy >/dev/null 2>&1 || deploy() { command boost __run deploy "$@"; }`,
		`git-update() { command boost __run git-update "$@"; }`,
		`_ok() {`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	for _, bad := range []string{"bad name", "x;rm", "9lives"} {
		if strings.Contains(out, bad) {
			t.Errorf("unsafe name %q must be skipped", bad)
		}
	}
	if _, err := Functions("zsh", nil); err == nil {
		t.Fatal("only bash")
	}
}
