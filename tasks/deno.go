package tasks

import (
	"encoding/json"
	"os"
)

func denoTasks(dir string) []Task {
	p := firstExisting(dir, "deno.json", "deno.jsonc")
	if p == "" {
		return nil
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	var cfg struct {
		Tasks map[string]any `json:"tasks"`
	}
	if json.Unmarshal(stripJSONComments(data), &cfg) != nil {
		return nil
	}
	var out []Task
	for name, v := range cfg.Tasks {
		desc := ""
		switch t := v.(type) {
		case string:
			desc = t
		case map[string]any:
			if d, ok := t["description"].(string); ok {
				desc = d
			} else if c, ok := t["command"].(string); ok {
				desc = c
			}
		}
		out = append(out, Task{Name: name, Source: "deno", Command: "deno task " + name, Desc: desc})
	}
	sortTasks(out)
	return out
}

func stripJSONComments(data []byte) []byte {
	var out []byte
	inString := false
	for i := 0; i < len(data); i++ {
		c := data[i]
		if inString {
			out = append(out, c)
			if c == '\\' && i+1 < len(data) {
				i++
				out = append(out, data[i])
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			out = append(out, c)
			continue
		}
		if c == '/' && i+1 < len(data) && data[i+1] == '/' {
			for i < len(data) && data[i] != '\n' {
				i++
			}
			out = append(out, '\n')
			continue
		}
		if c == '/' && i+1 < len(data) && data[i+1] == '*' {
			i += 2
			for i+1 < len(data) && !(data[i] == '*' && data[i+1] == '/') {
				i++
			}
			i++
			continue
		}
		out = append(out, c)
	}
	return out
}
