package history

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var zshExtended = regexp.MustCompile(`(?s)^: (\d+):\d+;(.*)$`)

func ReadZsh(path string) []Command {
	lines := readLines(path)
	var out []Command
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		for strings.HasSuffix(line, `\`) && i+1 < len(lines) {
			i++
			line = strings.TrimSuffix(line, `\`) + "\n" + lines[i]
		}
		if m := zshExtended.FindStringSubmatch(line); m != nil {
			sec, _ := strconv.ParseInt(m[1], 10, 64)
			out = append(out, Command{Text: m[2], Time: time.Unix(sec, 0)})
		} else if line != "" {
			out = append(out, Command{Text: line})
		}
	}
	return out
}
