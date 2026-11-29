package domain

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

type Confirm string

func (c *Confirm) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.ScalarNode {
		return fmt.Errorf("line %d: confirm must be true/false or a message", node.Line)
	}
	switch strings.ToLower(node.Value) {
	case "true", "yes":
		*c = "true"
	case "false", "no", "":
		*c = ""
	default:
		*c = Confirm(node.Value)
	}
	return nil
}

func (c Confirm) MarshalYAML() (any, error) {
	if c == "true" {
		return true, nil
	}
	return string(c), nil
}

func (c Confirm) Message(fallback string) string {
	if c == "" || c == "true" {
		return fallback
	}
	return string(c)
}
