package suggest

import (
	"sort"
	"strings"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/suggest/history"
)

type Suggestion struct {
	Command string
	Count   int
	Name    string
}

var boring = map[string]bool{
	"cd": true, "ls": true, "ll": true, "la": true, "pwd": true, "clear": true, "exit": true, "history": true,
	"cls": true, "dir": true, "z": true, "j": true, "fg": true, "bg": true, "jobs": true, "source": true, ".": true,
}

func Interesting(cmd string) bool {
	cmd = strings.TrimSpace(cmd)
	if len(cmd) < 15 || history.IsBoost(cmd) || strings.Contains(cmd, "\n") {
		return false
	}
	f := strings.Fields(cmd)
	return len(f) >= 2 && !boring[f[0]]
}

func Analyze(cmds []history.Command, existing, existingNames map[string]bool, minCount int) []Suggestion {
	weekAgo := time.Now().Add(-7 * 24 * time.Hour)
	hasTime := false
	for _, c := range cmds {
		if !c.Time.IsZero() {
			hasTime = true
			break
		}
	}
	counts := map[string]int{}
	for _, c := range cmds {
		text := strings.TrimSpace(c.Text)
		if !Interesting(text) || existing[text] {
			continue
		}
		if hasTime && !c.Time.IsZero() && c.Time.Before(weekAgo) {
			continue
		}
		counts[text]++
	}
	var out []Suggestion
	for text, n := range counts {
		if n >= minCount {
			out = append(out, Suggestion{Command: text, Count: n})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		si, sj := out[i].Count*len(out[i].Command), out[j].Count*len(out[j].Command)
		if si != sj {
			return si > sj
		}
		return out[i].Command < out[j].Command
	})
	used := map[string]bool{}
	for k := range existingNames {
		used[k] = true
	}
	for i := range out {
		out[i].Name = NameFor(out[i].Command, used)
		used[out[i].Name] = true
	}
	return out
}
