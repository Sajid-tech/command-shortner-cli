package tasks

import (
	"bufio"
	"os"
	"regexp"
	"strings"
)

var makeTarget = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9_./-]*)\s*:([^=].*)?$`)

func makeTasks(dir string) []Task {
	p := firstExisting(dir, "GNUmakefile", "makefile", "Makefile")
	if p == "" {
		return nil
	}
	f, err := os.Open(p)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []Task
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	prevComment := ""
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "#") {
			prevComment = strings.TrimSpace(strings.TrimLeft(line, "#"))
			continue
		}
		m := makeTarget.FindStringSubmatch(line)
		if m == nil {
			prevComment = ""
			continue
		}
		name := m[1]
		if seen[name] || strings.Contains(name, "%") || strings.HasPrefix(name, ".") || strings.Contains(name, "/") || strings.Contains(name, ".") {
			prevComment = ""
			continue
		}
		desc := prevComment
		if _, after, ok := strings.Cut(m[2], "##"); ok {
			desc = strings.TrimSpace(after)
		}
		seen[name] = true
		out = append(out, Task{Name: name, Source: "make", Command: "make " + name, Desc: desc})
		prevComment = ""
	}
	return out
}
