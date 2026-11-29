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
