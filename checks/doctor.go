package checks

import (
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/domain"
)

func Doctor(c domain.Checks, dir string) []Result {
	var out []Result
	for _, item := range c {
		switch strings.ToLower(item.Key) {
		case "files", "file", "env_file", "env_files":
			for _, f := range item.Value {
				out = append(out, File(dir, f))
			}
		case "env", "env_vars", "vars":
			for _, e := range item.Value {
				out = append(out, Env(e))
			}
		case "tools":
			for _, t := range item.Value {
				name, constraint, _ := strings.Cut(t, " ")
				out = append(out, Tool(name, strings.TrimSpace(constraint)))
			}
		default:
			constraint := ""
			if len(item.Value) > 0 {
				constraint = item.Value[0]
			}
			out = append(out, Tool(item.Key, constraint))
		}
	}
	return out
}
