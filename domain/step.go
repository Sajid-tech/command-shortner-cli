package domain

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

type Step []string

func (s *Step) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {
	case yaml.ScalarNode:
		*s = Step{node.Value}
		return nil
	case yaml.SequenceNode:
		var out []string
		if err := node.Decode(&out); err != nil {
			return err
		}
		*s = out
		return nil
	}
	return fmt.Errorf("line %d: a step must be a name or a list of names to run in parallel", node.Line)
}

func (s Step) MarshalYAML() (any, error) {
	if len(s) == 1 {
		return s[0], nil
	}
	return []string(s), nil
}

func (s Step) Parallel() bool { return len(s) > 1 }

func ParseChain(chain string) []Step {
	var steps []Step
	for _, part := range strings.Split(chain, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		var group Step
		for _, p := range strings.Split(part, "+") {
			if p = strings.TrimSpace(p); p != "" {
				group = append(group, p)
			}
		}
		if len(group) > 0 {
			steps = append(steps, group)
		}
	}
	return steps
}

func CountSteps(steps []Step) int {
	n := 0
	for _, s := range steps {
		n += len(s)
	}
	return n
}
