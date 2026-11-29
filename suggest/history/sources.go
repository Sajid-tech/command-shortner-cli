package history

import (
	"bufio"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type Source struct {
	Path string
	Read func(string) []Command
}

func ReadHookLog(path string) []Command {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []Command
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		ts, text, ok := strings.Cut(sc.Text(), "\t")
		if !ok {
			out = append(out, Command{Text: sc.Text()})
			continue
		}
		c := Command{Text: text}
		if sec, _ := strconv.ParseInt(ts, 10, 64); sec > 0 {
			c.Time = time.Unix(sec, 0)
		}
		out = append(out, c)
	}
	return out
}

func Sources(goos, shellName, home string) []Source {
	histfile := os.Getenv("HISTFILE")
	if histfile == "" || filepath.Base(histfile) == ".bash_history" {
		histfile = filepath.Join(home, ".zsh_history")
	}
	zsh := Source{histfile, ReadZsh}
	bash := Source{filepath.Join(home, ".bash_history"), ReadBash}
	fish := Source{filepath.Join(home, ".local", "share", "fish", "fish_history"), ReadFish}
	if goos == "windows" {
		return []Source{{PowerShellHistoryFile(), ReadPowerShell}, bash}
	}
	switch shellName {
	case "zsh":
		return []Source{zsh, bash, fish}
	case "fish":
		return []Source{fish, zsh, bash}
	default:
		return []Source{bash, zsh, fish}
	}
}

func ReadRecent(hookLog string, limit int) ([]Command, string) {
	if cmds := ReadHookLog(hookLog); len(cmds) > 0 {
		return tail(cmds, limit), "boost shell hook"
	}
	home, _ := os.UserHomeDir()
	for _, src := range Sources(runtime.GOOS, filepath.Base(os.Getenv("SHELL")), home) {
		if cmds := src.Read(src.Path); len(cmds) > 0 {
			return tail(cmds, limit), src.Path
		}
	}
	return nil, ""
}

func LastCommands(hookLog string, n int) []string {
	cmds, _ := ReadRecent(hookLog, 500)
	var out []string
	seen := map[string]bool{}
	for i := len(cmds) - 1; i >= 0 && len(out) < n; i-- {
		t := strings.TrimSpace(cmds[i].Text)
		if t == "" || IsBoost(t) || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

func tail(c []Command, n int) []Command {
	if n > 0 && len(c) > n {
		return c[len(c)-n:]
	}
	return c
}
