package history

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func data(t *testing.T, name string) string {
	t.Helper()
	dir, _ := os.Getwd()
	for {
		p := filepath.Join(dir, "test", "testdata", "history", name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
		if parent := filepath.Dir(dir); parent != dir {
			dir = parent
			continue
		}
		t.Fatal("testdata not found")
	}
}

func texts(c []Command) []string {
	var out []string
	for _, x := range c {
		out = append(out, x.Text)
	}
	return out
}

func TestReadZsh(t *testing.T) {
	got := ReadZsh(data(t, "zsh_history"))
	want := []string{"git status", "docker compose logs -f --tail=100 api", "echo first \nsecond line", "plain old entry"}
	if !reflect.DeepEqual(texts(got), want) || got[0].Time.Unix() != 1764400000 || !got[3].Time.IsZero() {
		t.Fatalf("%q", texts(got))
	}
}

func TestReadBash(t *testing.T) {
	got := ReadBash(data(t, "bash_history"))
	if !reflect.DeepEqual(texts(got), []string{"git status", "ls -la", "docker compose logs -f api"}) || got[1].Time.IsZero() == false {
		t.Fatalf("%+v", got)
	}
}

func TestReadFish(t *testing.T) {
	got := ReadFish(data(t, "fish_history"))
	if !reflect.DeepEqual(texts(got), []string{"git status", "echo a\\nb"}) || got[1].Time.Unix() != 1764400050 {
		t.Fatalf("%q", texts(got))
	}
}

func TestReadPowerShellAndHookLog(t *testing.T) {
	if got := ReadPowerShell(data(t, "ConsoleHost_history.txt")); len(got) != 2 {
		t.Fatal(got)
	}
	log := ReadHookLog(data(t, "commands.log"))
	if len(log) != 3 || log[0].Time.IsZero() == true || !log[1].Time.IsZero() || log[2].Text != "no-tab line" {
		t.Fatalf("%+v", log)
	}
}

func TestReadRecentAndLastCommands(t *testing.T) {
	dir := t.TempDir()
	logFile := filepath.Join(dir, "commands.log")
	os.WriteFile(logFile, []byte("0\tgit status\n0\tboost gs\n0\tnpm test\n0\tgit status\n"), 0o644)
	cmds, src := ReadRecent(logFile, 2)
	if src != "boost shell hook" || len(cmds) != 2 {
		t.Fatal(src, cmds)
	}
	if got := LastCommands(logFile, 5); !reflect.DeepEqual(got, []string{"git status", "npm test"}) {
		t.Fatalf("%q", got)
	}
}

func TestSourcesOrder(t *testing.T) {
	t.Setenv("HISTFILE", "")
	if s := Sources("linux", "zsh", "/h"); filepath.Base(s[0].Path) != ".zsh_history" {
		t.Fatal(s[0].Path)
	}
	if s := Sources("linux", "fish", "/h"); filepath.Base(s[0].Path) != "fish_history" {
		t.Fatal(s[0].Path)
	}
	if s := Sources("windows", "", "/h"); filepath.Base(s[0].Path) != "ConsoleHost_history.txt" {
		t.Fatal(s[0].Path)
	}
	if !IsBoost("boost add x") || !IsBoost("/usr/bin/command-shortner list") || IsBoost("git status") || !IsBoost("") {
		t.Fatal("IsBoost")
	}
}
