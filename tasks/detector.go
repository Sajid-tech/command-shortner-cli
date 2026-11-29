package tasks

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Task struct {
	Name    string
	Source  string
	Command string
	Desc    string
	Dir     string
}

func (t Task) Qualified() string { return t.Source + ":" + t.Name }

var sourceOrder = []string{"npm", "pnpm", "yarn", "bun", "deno", "make", "just", "task", "composer", "poetry", "pdm", "uv", "poe", "python", "cargo", "go", "docker"}

func rank(source string) int {
	for i, s := range sourceOrder {
		if s == source {
			return i
		}
	}
	return len(sourceOrder)
}

func Detect(dir string) []Task {
	var out []Task
	out = append(out, nodeTasks(dir)...)
	out = append(out, denoTasks(dir)...)
	out = append(out, makeTasks(dir)...)
	out = append(out, justTasks(dir)...)
	out = append(out, taskfileTasks(dir)...)
	out = append(out, composerTasks(dir)...)
	out = append(out, pythonTasks(dir)...)
	out = append(out, cargoTasks(dir)...)
	out = append(out, goTasks(dir)...)
	out = append(out, composeTasks(dir)...)
	for i := range out {
		out[i].Dir = dir
	}
	sort.SliceStable(out, func(i, j int) bool { return rank(out[i].Source) < rank(out[j].Source) })
	return out
}

func DetectUp(start, stop string) ([]Task, string) {
	dir := start
	for {
		if t := Detect(dir); len(t) > 0 {
			return t, dir
		}
		if dir == stop || stop == "" {
			return nil, ""
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, ""
		}
		dir = parent
	}
}

func Find(list []Task, name string) (Task, bool) {
	if src, n, ok := strings.Cut(name, ":"); ok {
		for _, t := range list {
			if t.Source == src && t.Name == n {
				return t, true
			}
		}
	}
	for _, t := range list {
		if t.Name == name {
			return t, true
		}
	}
	return Task{}, false
}

func exists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

func firstExisting(dir string, names ...string) string {
	for _, n := range names {
		if exists(dir, n) {
			return filepath.Join(dir, n)
		}
	}
	return ""
}

func sortTasks(t []Task) {
	sort.Slice(t, func(i, j int) bool { return t[i].Name < t[j].Name })
}
