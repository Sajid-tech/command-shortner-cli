package tasks

import (
	"os"

	"gopkg.in/yaml.v3"
)

func taskfileTasks(dir string) []Task {
	p := firstExisting(dir, "Taskfile.yml", "Taskfile.yaml", "taskfile.yml", "taskfile.yaml")
	if p == "" {
		return nil
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	var tf struct {
		Tasks map[string]yaml.Node `yaml:"tasks"`
	}
	if yaml.Unmarshal(data, &tf) != nil {
		return nil
	}
	var out []Task
	for name, node := range tf.Tasks {
		var meta struct {
			Desc     string `yaml:"desc"`
			Internal bool   `yaml:"internal"`
		}
		_ = node.Decode(&meta)
		if meta.Internal {
			continue
		}
		out = append(out, Task{Name: name, Source: "task", Command: "task " + name, Desc: meta.Desc})
	}
	sortTasks(out)
	return out
}
