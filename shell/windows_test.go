//go:build windows

package shell

import (
	"context"
	"os/exec"
	"strings"
	"testing"
)

func runShell(t *testing.T, s Shell, command string) (string, int) {
	t.Helper()
	out, err := s.Command(context.Background(), command).CombinedOutput()
	return strings.TrimSpace(string(out)), ExitCode(err)
}

func TestWindowsPowerShellChains(t *testing.T) {
	shells := []Shell{FromPath("powershell")}
	if p, err := exec.LookPath("pwsh"); err == nil {
		shells = append(shells, FromPath(p))
	}
	for _, s := range shells {
		t.Run(s.Path, func(t *testing.T) {
			if out, code := runShell(t, s, "cmd /c exit 0 && Write-Output second"); code != 0 || out != "second" {
				t.Fatalf("&& after success: %q %d", out, code)
			}
			if out, code := runShell(t, s, "cmd /c exit 3 && Write-Output never"); code != 3 || strings.Contains(out, "never") {
				t.Fatalf("&& after failure: %q %d", out, code)
			}
			if out, code := runShell(t, s, "cmd /c exit 2 || Write-Output rescued"); code != 0 || out != "rescued" {
				t.Fatalf("||: %q %d", out, code)
			}
			if out, code := runShell(t, s, "Write-Output 'a && b'"); code != 0 || out != "a && b" {
				t.Fatalf("quoted: %q %d", out, code)
			}
			if out, code := runShell(t, s, "cmd /c exit 1 && Write-Output x; Write-Output after"); code != 0 || out != "after" {
				t.Fatalf("; after chain: %q %d", out, code)
			}
			if _, code := runShell(t, s, "cmd /c exit 5"); code != 5 {
				t.Fatalf("exit code: %d", code)
			}
			if out, code := runShell(t, s, "Get-Date -Format yyyy && Write-Output done"); code != 0 || !strings.HasSuffix(out, "done") {
				t.Fatalf("cmdlets: %q %d", out, code)
			}
		})
	}
}

func TestWindowsCmdFastPath(t *testing.T) {
	s := Detect("")
	if !s.Auto {
		t.Skip("BOOST_SHELL is set")
	}
	if got := s.For("cmd /c exit 0 && where cmd"); got.Kind != KindCmd {
		t.Fatalf("expected cmd fast path, got %#v", got)
	}
	if out, code := runShell(t, s, `cmd /c echo "hello world"`); code != 0 || out != `"hello world"` {
		t.Fatalf("quotes through cmd: %q %d", out, code)
	}
	if out, code := runShell(t, s, "cmd /c exit 4 && cmd /c echo never"); code != 4 || strings.Contains(out, "never") {
		t.Fatalf("cmd &&: %q %d", out, code)
	}
	if out, code := runShell(t, s, "cmd /c exit 4 || cmd /c echo rescued"); code != 0 || out != "rescued" {
		t.Fatalf("cmd ||: %q %d", out, code)
	}
}
