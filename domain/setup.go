package domain

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

type CheckItem struct {
	Key   string
	Value []string
}

type Checks []CheckItem

func (c *Checks) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: check must be a map", node.Line)
	}
	var out Checks
	for i := 0; i+1 < len(node.Content); i += 2 {
		var list StringList
		if err := node.Content[i+1].Decode(&list); err != nil {
			return err
		}
		out = append(out, CheckItem{Key: node.Content[i].Value, Value: list})
	}
	*c = out
	return nil
}

func (c Checks) MarshalYAML() (any, error) {
	out := yaml.Node{Kind: yaml.MappingNode}
	for _, item := range c {
		val := &yaml.Node{}
		if err := val.Encode(StringList(item.Value)); err != nil {
			return nil, err
		}
		out.Content = append(out.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: item.Key}, val)
	}
	return &out, nil
}

type Setup struct {
	Check Checks   `yaml:"check,omitempty"`
	Steps []string `yaml:"steps,omitempty"`
}

type MCPConfig struct {
	Allow StringList `yaml:"allow,omitempty"`
}
