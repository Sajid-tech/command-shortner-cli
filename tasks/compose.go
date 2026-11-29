package tasks

import (
	"os"

	"gopkg.in/yaml.v3"
)

func composeTasks(dir string) []Task {
	p := firstExisting(dir, "compose.yaml", "compose.yml", "docker-compose.yml", "docker-compose.yaml")
	if p == "" {
		return nil
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	var c struct {
		Services map[string]yaml.Node `yaml:"services"`
	}
	if yaml.Unmarshal(data, &c) != nil {
		return nil
	}
	var out []Task
	for name := range c.Services {
		out = append(out, Task{Name: name, Source: "docker", Command: "docker compose up " + name, Desc: "Start the " + name + " service"})
	}
	sortTasks(out)
	return out
}
