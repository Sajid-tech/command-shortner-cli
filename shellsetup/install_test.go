package shellsetup

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func read(t *testing.T, p string) string {
	t.Helper()
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestBlockPerShell(t *testing.T) {
	cases := map[string]string{
		"bash":       `command -v boost >/dev/null 2>&1 && eval "$(boost shell bash)"`,
		"zsh":        `eval "$(boost shell zsh)"`,
		"fish":       "if command -q boost; boost shell fish | source; end",
		"powershell": "Get-Command boost -ErrorAction SilentlyContinue",
	}
	for shell, want := range cases {
		b := Block(shell)
		if !strings.Contains(b, want) || !strings.HasPrefix(b, markerStart) || !strings.HasSuffix(b, markerEnd+"\n") {
			t.Errorf("%s:\n%s", shell, b)
		}
	}
}

func TestInstallIntoExistingFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), ".bashrc")
	os.WriteFile(file, []byte("export A=1\nalias ll='ls -la'"), 0o600)
	added, err := Install(Target{Shell: "bash", File: file})
	if err != nil || !added {
		t.Fatal(added, err)
	}
	text := read(t, file)
	if !strings.HasPrefix(text, "export A=1\nalias ll='ls -la'\n\n"+markerStart) {
		t.Fatalf("existing content must be kept, with the block after it:\n%s", text)
	}
	if info, _ := os.Stat(file); runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatal("file permissions are kept")
	}
	again, _ := Install(Target{Shell: "bash", File: file})
	if again || strings.Count(read(t, file), markerStart) != 1 {
		t.Fatal("must never add the line twice")
	}
}

func TestInstallCreatesFiles(t *testing.T) {
	file := filepath.Join(t.TempDir(), "fish", "config.fish")
	if added, err := Install(Target{Shell: "fish", File: file}); err != nil || !added {
		t.Fatal(err)
	}
	if read(t, file) != Block("fish") {
		t.Fatal(read(t, file))
	}
}

func TestManualSetupIsRespected(t *testing.T) {
	file := filepath.Join(t.TempDir(), ".zshrc")
	os.WriteFile(file, []byte(`eval "$(boost shell zsh)"`+"\n"), 0o644)
	if added, _ := Install(Target{Shell: "zsh", File: file}); added {
		t.Fatal("a line the user added by hand counts as set up")
	}
}

func TestUninstallRestoresFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), ".bashrc")
	original := "export A=1\nalias ll='ls -la'\n"
	os.WriteFile(file, []byte(original), 0o644)
	Install(Target{Shell: "bash", File: file})
	os.WriteFile(file, []byte(read(t, file)+"export B=2\n"), 0o644)
	removed, err := Uninstall(file)
	if err != nil || !removed {
		t.Fatal(err)
	}
	if got := read(t, file); got != original+"export B=2\n" {
		t.Fatalf("%q", got)
	}
	if removed, _ := Uninstall(file); removed {
		t.Fatal("nothing left to remove")
	}
	if removed, err := Uninstall(filepath.Join(t.TempDir(), "missing")); removed || err != nil {
		t.Fatal("missing file is fine")
	}
}

func TestUninstallOnlyBlock(t *testing.T) {
	file := filepath.Join(t.TempDir(), ".bashrc")
	Install(Target{Shell: "bash", File: file})
	Uninstall(file)
	if got := read(t, file); got != "" {
		t.Fatalf("%q", got)
	}
}
