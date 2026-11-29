package tasks

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func composerTasks(dir string) []Task {
	data, err := os.ReadFile(filepath.Join(dir, "composer.json"))
	if err != nil {
		return nil
	}
	var c struct {
		Scripts map[string]any `json:"scripts"`
	}
	if json.Unmarshal(data, &c) != nil {
		return nil
	}
	var out []Task
	for name, v := range c.Scripts {
		desc, _ := v.(string)
		out = append(out, Task{Name: name, Source: "composer", Command: "composer run-script " + name, Desc: desc})
	}
	sortTasks(out)
	return out
}
