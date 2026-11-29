package transfer

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/domain"
)

type ShellAlias struct {
	Name    string
	Command string
	Source  string
}

var (
	posixAlias = regexp.MustCompile(`^\s*alias\s+(?:--\s+)?([A-Za-z0-9_.-]+)=(?:'((?:[^']|'\\'')*)'|"((?:[^"\\]|\\.)*)"|(\S+))\s*(?:#.*)?$`)
	fishAlias  = regexp.MustCompile(`^\s*alias\s+([A-Za-z0-9_.-]+)\s+(?:'([^']*)'|"([^"]*)"|(\S.*))\s*$`)
	fishAbbr   = regexp.MustCompile(`^\s*abbr\s+(?:-a\s+|--add\s+)?(?:-g\s+|--global\s+)?([A-Za-z0-9_.-]+)\s+(?:'([^']*)'|"([^"]*)"|(\S.*))\s*$`)
	psAlias    = regexp.MustCompile(`(?i)^\s*function\s+([A-Za-z0-9_.-]+)\s*\{\s*(.+?)\s*\}\s*$`)
)

func ShellRCFiles() []string {
	home, _ := os.UserHomeDir()
	files := []string{
		filepath.Join(home, ".bashrc"),
		filepath.Join(home, ".bash_aliases"),
		filepath.Join(home, ".bash_profile"),
		filepath.Join(home, ".zshrc"),
		filepath.Join(home, ".zsh_aliases"),
		filepath.Join(home, ".aliases"),
		filepath.Join(home, ".config", "fish", "config.fish"),
	}
	if zdot := os.Getenv("ZDOTDIR"); zdot != "" {
		files = append(files, filepath.Join(zdot, ".zshrc"))
	}
	if runtime.GOOS == "windows" {
		docs := filepath.Join(home, "Documents")
		files = append(files,
			filepath.Join(docs, "PowerShell", "Microsoft.PowerShell_profile.ps1"),
			filepath.Join(docs, "WindowsPowerShell", "Microsoft.PowerShell_profile.ps1"),
		)
	}
	return files
}

func ReadShellAliases(files []string) []ShellAlias {
	var out []ShellAlias
	seen := map[string]bool{}
	for _, path := range files {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		isFish := strings.HasSuffix(path, ".fish")
		isPS := strings.HasSuffix(strings.ToLower(path), ".ps1")
		for sc.Scan() {
			line := sc.Text()
			var name, cmd string
			switch {
			case isPS:
				if m := psAlias.FindStringSubmatch(line); m != nil && !strings.Contains(m[2], "$args") {
					name, cmd = m[1], m[2]
				}
			case isFish:
				if m := posixAlias.FindStringSubmatch(line); m != nil {
					name, cmd = m[1], pick(m[2:])
				} else if m := fishAlias.FindStringSubmatch(line); m != nil {
					name, cmd = m[1], pick(m[2:])
				} else if m := fishAbbr.FindStringSubmatch(line); m != nil {
					name, cmd = m[1], pick(m[2:])
				}
			default:
				if m := posixAlias.FindStringSubmatch(line); m != nil {
					name = m[1]
					cmd = pick(m[2:])
					if m[2] != "" {
						cmd = strings.ReplaceAll(cmd, `'\''`, "'")
					}
				}
			}
			cmd = strings.TrimSpace(cmd)
			if name == "" || cmd == "" || seen[name] || domain.ValidateName(name) != nil {
				continue
			}
			seen[name] = true
			out = append(out, ShellAlias{Name: name, Command: cmd, Source: path})
		}
		f.Close()
	}
	return out
}

func pick(groups []string) string {
	for _, g := range groups {
		if g != "" {
			return g
		}
	}
	return ""
}
