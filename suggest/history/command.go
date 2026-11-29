package history

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Command struct {
	Text string
	Time time.Time
}

func IsBoost(cmd string) bool {
	f := strings.Fields(cmd)
	if len(f) == 0 {
		return true
	}
	first := filepath.Base(f[0])
	return first == "boost" || first == "command-shortner" || first == "boost.exe"
}

func readLines(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	text := strings.ToValidUTF8(string(data), "")
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}
