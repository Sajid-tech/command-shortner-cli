package tasks

import (
	"bufio"
	"os"
	"regexp"
	"strings"
)

var justRecipe = regexp.MustCompile(`^@?([A-Za-z0-9_-]+)(\s+[^:=]*)?:([^=]|$)`)

func justTasks(dir string) []Task {
	p := firstExisting(dir, "justfile", "Justfile", ".justfile")
	if p == "" {
		return nil
	}
	f, err := os.Open(p)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []Task
	sc := bufio.NewScanner(f)
	prevComment := ""
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "#") {
			prevComment = strings.TrimSpace(strings.TrimLeft(line, "#"))
			continue
		}
		if line == "" || line[0] == ' ' || line[0] == '\t' || strings.HasPrefix(line, "[") {
			if !strings.HasPrefix(line, "[") {
				prevComment = ""
			}
			continue
		}
		for _, kw := range []string{"set ", "export ", "alias ", "import ", "mod "} {
			if strings.HasPrefix(line, kw) {
				line = ""
			}
		}
		m := justRecipe.FindStringSubmatch(line)
		if m == nil || strings.HasPrefix(m[1], "_") {
			prevComment = ""
			continue
		}
		out = append(out, Task{Name: m[1], Source: "just", Command: "just " + m[1], Desc: prevComment})
		prevComment = ""
	}
	return out
}
