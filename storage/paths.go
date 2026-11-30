package storage

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func Home() string {
	if v := os.Getenv("BOOST_HOME"); v != "" {
		return v
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "boost")
}

func ConfigFile() string  { return filepath.Join(Home(), "config.yaml") }
func StateFile() string   { return filepath.Join(Home(), "state.json") }
func HistoryFile() string { return filepath.Join(Home(), "history.jsonl") }
func LogsDir() string     { return filepath.Join(Home(), "logs") }
func StackDir() string    { return filepath.Join(Home(), "stack") }
func CommandLog() string  { return filepath.Join(Home(), "commands.log") }

func EnsureHome() error {
	if err := os.MkdirAll(Home(), PrivateDir); err != nil {
		return err
	}
	GiveBackToSudoUser(Home())
	return nil
}

func LegacyConfigFiles() []string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		return []string{filepath.Join(home, "Library", "Preferences", "command-shortner-nodejs", "config.json")}
	case "windows":
		if appData := os.Getenv("APPDATA"); appData != "" {
			return []string{filepath.Join(appData, "command-shortner-nodejs", "Config", "config.json")}
		}
		return nil
	default:
		base := os.Getenv("XDG_CONFIG_HOME")
		if base == "" {
			base = filepath.Join(home, ".config")
		}
		return []string{filepath.Join(base, "command-shortner-nodejs", "config.json")}
	}
}

func ExpandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[1:])
		}
	}
	return p
}
