package domain

import (
	"fmt"
	"runtime"
	"strings"

	"gopkg.in/yaml.v3"
)

type RunSpec struct {
	Default string
	Linux   string
	Darwin  string
	Windows string
}

func (r RunSpec) IsZero() bool {
	return r.Default == "" && r.Linux == "" && r.Darwin == "" && r.Windows == ""
}

func (r RunSpec) HasOSVariants() bool {
	return r.Linux != "" || r.Darwin != "" || r.Windows != ""
}

func (r RunSpec) ForOS(goos string) string {
	switch goos {
	case "linux":
		if r.Linux != "" {
			return r.Linux
		}
	case "darwin":
		if r.Darwin != "" {
			return r.Darwin
		}
	case "windows":
		if r.Windows != "" {
			return r.Windows
		}
	}
	return r.Default
}

func (r RunSpec) Current() string { return r.ForOS(runtime.GOOS) }

func (r RunSpec) Remote() string {
	if r.Linux != "" {
		return r.Linux
	}
	return r.Default
}

func (r RunSpec) Variants() [][2]string {
	var out [][2]string
	if r.Default != "" {
		out = append(out, [2]string{"default", r.Default})
	}
	if r.Linux != "" {
		out = append(out, [2]string{"linux", r.Linux})
	}
	if r.Darwin != "" {
		out = append(out, [2]string{"mac", r.Darwin})
	}
	if r.Windows != "" {
		out = append(out, [2]string{"windows", r.Windows})
	}
	return out
}

func (r *RunSpec) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {
	case yaml.ScalarNode:
		r.Default = node.Value
		return nil
	case yaml.MappingNode:
		raw := map[string]string{}
		if err := node.Decode(&raw); err != nil {
			return err
		}
		for k, v := range raw {
			switch strings.ToLower(k) {
			case "default", "all", "any":
				r.Default = v
			case "linux":
				r.Linux = v
			case "mac", "macos", "darwin", "osx":
				r.Darwin = v
			case "windows", "win", "win32":
				r.Windows = v
			default:
				return fmt.Errorf("line %d: unknown OS %q (use default, linux, mac or windows)", node.Line, k)
			}
		}
		return nil
	}
	return fmt.Errorf("line %d: run must be a string or a map of OS to command", node.Line)
}

func (r RunSpec) MarshalYAML() (any, error) {
	if !r.HasOSVariants() {
		return r.Default, nil
	}
	out := yaml.Node{Kind: yaml.MappingNode}
	for _, v := range r.Variants() {
		out.Content = append(out.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: v[0]},
			&yaml.Node{Kind: yaml.ScalarNode, Value: v[1]},
		)
	}
	return &out, nil
}
