package tasks

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

func pythonTasks(dir string) []Task {
	data, err := os.ReadFile(filepath.Join(dir, "pyproject.toml"))
	if err != nil {
		return nil
	}
	var py struct {
		Project struct {
			Scripts map[string]string `toml:"scripts"`
		} `toml:"project"`
		Tool struct {
			Poetry struct {
				Scripts map[string]any `toml:"scripts"`
			} `toml:"poetry"`
			PDM struct {
				Scripts map[string]any `toml:"scripts"`
			} `toml:"pdm"`
			Poe struct {
				Tasks map[string]any `toml:"tasks"`
			} `toml:"poe"`
		} `toml:"tool"`
	}
	if _, err := toml.Decode(string(data), &py); err != nil {
		return nil
	}
	var out []Task
	seen := map[string]bool{}
	add := func(t Task) {
		if !seen[t.Name] {
			seen[t.Name] = true
			out = append(out, t)
		}
	}
	for name := range py.Tool.Poe.Tasks {
		add(Task{Name: name, Source: "poe", Command: "poe " + name})
	}
	for name := range py.Tool.PDM.Scripts {
		if name == "_" {
			continue
		}
		add(Task{Name: name, Source: "pdm", Command: "pdm run " + name})
	}
	for name, target := range py.Tool.Poetry.Scripts {
		desc, _ := target.(string)
		add(Task{Name: name, Source: "poetry", Command: "poetry run " + name, Desc: desc})
	}
	runner, source := "", "python"
	switch {
	case exists(dir, "uv.lock"):
		runner, source = "uv run ", "uv"
	case exists(dir, "poetry.lock"):
		runner, source = "poetry run ", "poetry"
	case exists(dir, "pdm.lock"):
		runner, source = "pdm run ", "pdm"
	}
	for name, target := range py.Project.Scripts {
		add(Task{Name: name, Source: source, Command: runner + name, Desc: target})
	}
	sortTasks(out)
	return out
}
