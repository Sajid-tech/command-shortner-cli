package domain

import "gopkg.in/yaml.v3"

type Service struct {
	Run     RunSpec           `yaml:"run,omitempty"`
	Cwd     string            `yaml:"cwd,omitempty"`
	Env     map[string]string `yaml:"env,omitempty"`
	Port    int               `yaml:"port,omitempty"`
	WaitFor StringList        `yaml:"wait_for,omitempty"`
}

func (s *Service) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		s.Run = RunSpec{Default: node.Value}
		return nil
	}
	type plain Service
	var p plain
	if err := node.Decode(&p); err != nil {
		return err
	}
	*s = Service(p)
	return nil
}
