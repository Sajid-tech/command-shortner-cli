package history

import (
	"strconv"
	"strings"
	"time"
)

func ReadFish(path string) []Command {
	var out []Command
	for _, line := range readLines(path) {
		switch {
		case strings.HasPrefix(line, "- cmd: "):
			out = append(out, Command{Text: unescapeFish(strings.TrimPrefix(line, "- cmd: "))})
		case strings.HasPrefix(line, "  when: ") && len(out) > 0:
			sec, _ := strconv.ParseInt(strings.TrimPrefix(line, "  when: "), 10, 64)
			out[len(out)-1].Time = time.Unix(sec, 0)
		}
	}
	return out
}

func unescapeFish(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case 'n':
				b.WriteByte('\n')
				i++
				continue
			case '\\':
				b.WriteByte('\\')
				i++
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
