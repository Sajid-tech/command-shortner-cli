package transfer

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/domain"
	"gopkg.in/yaml.v3"
)

type Parsed struct {
	Aliases map[string]*domain.Alias
	Skipped []string
}

func ParseFile(path string) (*Parsed, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	ext := strings.ToLower(filepath.Ext(path))
	var raw map[string]any
	if ext == ".yaml" || ext == ".yml" {
		var f config.File
		if err := yaml.Unmarshal(data, &f); err != nil {
			return nil, err
		}
		return validate(f.Aliases), nil
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("%s is not valid JSON: %w", path, err)
	}
	if aliases, ok := raw["aliases"].(map[string]any); ok {
		if _, hasVersion := raw["version"]; hasVersion {
			return fromGeneric(aliases)
		}
	}
	return fromGeneric(raw)
}

func fromGeneric(m map[string]any) (*Parsed, error) {
	out := map[string]*domain.Alias{}
	var invalid []string
	for name, v := range m {
		switch v.(type) {
		case string, map[string]any, []any:
		default:
			invalid = append(invalid, name)
			continue
		}
		data, err := yaml.Marshal(v)
		if err != nil {
			invalid = append(invalid, name)
			continue
		}
		var a domain.Alias
		if err := yaml.Unmarshal(data, &a); err != nil {
			invalid = append(invalid, name)
			continue
		}
		out[name] = &a
	}
	p := validate(out)
	p.Skipped = append(p.Skipped, invalid...)
	sort.Strings(p.Skipped)
	return p, nil
}

func validate(in map[string]*domain.Alias) *Parsed {
	p := &Parsed{Aliases: map[string]*domain.Alias{}}
	for name, a := range in {
		if a == nil || domain.ValidateName(name) != nil || (a.Run.IsZero() && !a.IsWorkflow()) {
			p.Skipped = append(p.Skipped, name)
			continue
		}
		p.Aliases[name] = a
	}
	sort.Strings(p.Skipped)
	return p
}
