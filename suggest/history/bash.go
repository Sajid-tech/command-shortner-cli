package history

import (
	"strconv"
	"strings"
	"time"
)

func ReadBash(path string) []Command {
	var out []Command
	var ts time.Time
	for _, line := range readLines(path) {
		if strings.HasPrefix(line, "#") {
			if sec, err := strconv.ParseInt(line[1:], 10, 64); err == nil {
				ts = time.Unix(sec, 0)
				continue
			}
		}
		if line != "" {
			out = append(out, Command{Text: line, Time: ts})
			ts = time.Time{}
		}
	}
	return out
}
