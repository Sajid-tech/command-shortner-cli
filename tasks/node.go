package tasks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

func nodeTasks(dir string) []Task {
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return nil
	}
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if json.Unmarshal(data, &pkg) != nil {
		return nil
	}
	runner := "npm"
	switch {
	case exists(dir, "pnpm-lock.yaml"):
		runner = "pnpm"
	case exists(dir, "yarn.lock"):
		runner = "yarn"
	case exists(dir, "bun.lockb"), exists(dir, "bun.lock"):
		runner = "bun"
	}
	var out []Task
	for name, script := range pkg.Scripts {
		if strings.HasPrefix(name, "pre") || strings.HasPrefix(name, "post") {
			base := strings.TrimPrefix(strings.TrimPrefix(name, "pre"), "post")
			if _, ok := pkg.Scripts[base]; ok {
				continue
			}
		}
		cmd := runner + " run " + name
		if runner == "yarn" {
			cmd = "yarn " + name
		}
		out = append(out, Task{Name: name, Source: runner, Command: cmd, Desc: script})
	}
	sortTasks(out)
	return out
}
