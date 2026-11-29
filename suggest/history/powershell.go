package history

import (
	"os"
	"path/filepath"
)

func PowerShellHistoryFile() string {
	return filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "PowerShell", "PSReadLine", "ConsoleHost_history.txt")
}

func ReadPowerShell(path string) []Command {
	var out []Command
	for _, line := range readLines(path) {
		if line != "" {
			out = append(out, Command{Text: line})
		}
	}
	return out
}
