package domain

import (
	"strings"

	"gopkg.in/yaml.v3"
)

type Alias struct {
	Run             RunSpec           `yaml:"run,omitempty"`
	Desc            string            `yaml:"desc,omitempty"`
	Tags            StringList        `yaml:"tags,omitempty"`
	Cwd             string            `yaml:"cwd,omitempty"`
	Env             map[string]string `yaml:"env,omitempty"`
	Confirm         Confirm           `yaml:"confirm,omitempty"`
	Require         *Require          `yaml:"require,omitempty"`
	Steps           []Step            `yaml:"steps,omitempty"`
	Retry           int               `yaml:"retry,omitempty"`
	ContinueOnError bool              `yaml:"continue_on_error,omitempty"`
	Log             bool              `yaml:"log,omitempty"`
	Agent           bool              `yaml:"agent,omitempty"`
}

type aliasShadow struct {
	Run             RunSpec           `yaml:"run,omitempty"`
	Desc            string            `yaml:"desc,omitempty"`
	Description     string            `yaml:"description,omitempty"`
	Tags            StringList        `yaml:"tags,omitempty"`
	Tag             StringList        `yaml:"tag,omitempty"`
	Cwd             string            `yaml:"cwd,omitempty"`
	Env             map[string]string `yaml:"env,omitempty"`
	Confirm         Confirm           `yaml:"confirm,omitempty"`
	Require         *Require          `yaml:"require,omitempty"`
	Steps           []Step            `yaml:"steps,omitempty"`
	Chain           []Step            `yaml:"chain,omitempty"`
	Retry           int               `yaml:"retry,omitempty"`
	ContinueOnError bool              `yaml:"continue_on_error,omitempty"`
	Log             bool              `yaml:"log,omitempty"`
	Agent           bool              `yaml:"agent,omitempty"`
}

func NewAlias(command string) *Alias {
	return &Alias{Run: RunSpec{Default: command}}
}

func (a *Alias) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		a.Run = RunSpec{Default: node.Value}
		return nil
	}
	if node.Kind == yaml.SequenceNode {
		var steps []Step
		if err := node.Decode(&steps); err != nil {
			return err
		}
		a.Steps = steps
		return nil
	}
	var s aliasShadow
	if err := node.Decode(&s); err != nil {
		return err
	}
	desc := s.Desc
	if desc == "" {
		desc = s.Description
	}
	*a = Alias{
		Run:             s.Run,
		Desc:            desc,
		Tags:            append(s.Tags, s.Tag...),
		Cwd:             s.Cwd,
		Env:             s.Env,
		Confirm:         s.Confirm,
		Require:         s.Require,
		Steps:           append(s.Steps, s.Chain...),
		Retry:           s.Retry,
		ContinueOnError: s.ContinueOnError,
		Log:             s.Log,
		Agent:           s.Agent,
	}
	return nil
}

func (a *Alias) IsSimple() bool {
	return !a.Run.HasOSVariants() && a.Run.Default != "" && a.Desc == "" && len(a.Tags) == 0 &&
		a.Cwd == "" && len(a.Env) == 0 && a.Confirm == "" && a.Require.IsZero() && len(a.Steps) == 0 &&
		a.Retry == 0 && !a.ContinueOnError && !a.Log && !a.Agent
}

func (a Alias) MarshalYAML() (any, error) {
	if a.IsSimple() {
		return a.Run.Default, nil
	}
	type plain Alias
	p := plain(a)
	if p.Require.IsZero() {
		p.Require = nil
	}
	return p, nil
}

func (a *Alias) IsWorkflow() bool { return len(a.Steps) > 0 }

func (a *Alias) Summary() string {
	if a.IsWorkflow() {
		var parts []string
		for _, s := range a.Steps {
			if s.Parallel() {
				parts = append(parts, "["+strings.Join(s, " + ")+"]")
			} else {
				parts = append(parts, s[0])
			}
		}
		return "workflow: " + strings.Join(parts, " → ")
	}
	if cmd := a.Run.Current(); cmd != "" {
		return cmd
	}
	return a.Run.Default
}

func (a *Alias) HasTag(tag string) bool {
	for _, t := range a.Tags {
		if strings.EqualFold(t, tag) {
			return true
		}
	}
	return false
}

func (a *Alias) Clone() *Alias {
	data, _ := yaml.Marshal(a)
	var out Alias
	_ = yaml.Unmarshal(data, &out)
	return &out
}

func (a *Alias) Equal(b *Alias) bool {
	x, _ := yaml.Marshal(a)
	y, _ := yaml.Marshal(b)
	return string(x) == string(y)
}
