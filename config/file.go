package config

import (
	"bytes"
	"sort"

	"github.com/Sajid-tech/command-shortner-cli/domain"
	"gopkg.in/yaml.v3"
)

type File struct {
	Aliases  map[string]*domain.Alias     `yaml:"aliases,omitempty"`
	Envs     map[string]domain.Profile    `yaml:"envs,omitempty"`
	Stack    map[string]*domain.Service   `yaml:"stack,omitempty"`
	Setup    *domain.Setup                `yaml:"setup,omitempty"`
	Hosts    map[string]domain.StringList `yaml:"hosts,omitempty"`
	MCP      *domain.MCPConfig            `yaml:"mcp,omitempty"`
	Settings domain.Settings              `yaml:"settings,omitempty"`
}

func (f *File) ensure() {
	if f.Aliases == nil {
		f.Aliases = map[string]*domain.Alias{}
	}
}

func Parse(data []byte) (*File, error) {
	var f File
	if len(bytes.TrimSpace(data)) > 0 {
		if err := yaml.Unmarshal(data, &f); err != nil {
			return nil, err
		}
	}
	for name, a := range f.Aliases {
		if a == nil {
			delete(f.Aliases, name)
		}
	}
	f.ensure()
	return &f, nil
}

func Marshal(f *File) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(f); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	out := buf.Bytes()
	if string(bytes.TrimSpace(out)) == "{}" {
		return []byte("aliases: {}\n"), nil
	}
	return out, nil
}

func SortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
