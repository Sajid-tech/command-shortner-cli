package shared

import (
	"fmt"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/config"
)

func ScopeFromFlags(project, global bool) (config.Scope, error) {
	if project && global {
		return "", fmt.Errorf("use either --project or --global, not both")
	}
	if project {
		if app.Get().WS().Project == nil {
			return "", fmt.Errorf("there is no .boost.yaml here yet; create one with: boost init")
		}
		return config.ScopeProject, nil
	}
	return config.ScopeGlobal, nil
}

func ParseEnvPairs(pairs []string) (map[string]string, error) {
	if len(pairs) == 0 {
		return nil, nil
	}
	out := map[string]string{}
	for _, p := range pairs {
		k, v, ok := strings.Cut(p, "=")
		if !ok || k == "" {
			return nil, fmt.Errorf("--env needs KEY=VALUE, got %q", p)
		}
		out[k] = v
	}
	return out, nil
}
