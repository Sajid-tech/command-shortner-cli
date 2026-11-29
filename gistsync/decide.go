package gistsync

import (
	"time"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/domain"
	"gopkg.in/yaml.v3"
)

type Action string

const (
	ActionNone     Action = "none"
	ActionPush     Action = "push"
	ActionPull     Action = "pull"
	ActionConflict Action = "conflict"
)

type Situation struct {
	LocalModified  time.Time
	RemoteModified time.Time
	LastSync       time.Time
	RemoteEmpty    bool
	ForcePush      bool
	ForcePull      bool
}

func Decide(s Situation) Action {
	switch {
	case s.ForcePush:
		return ActionPush
	case s.ForcePull:
		return ActionPull
	case s.RemoteEmpty:
		return ActionPush
	}
	local := s.LocalModified.After(s.LastSync)
	remote := s.RemoteModified.After(s.LastSync)
	switch {
	case local && remote:
		return ActionConflict
	case remote:
		return ActionPull
	case local:
		return ActionPush
	}
	return ActionNone
}

type Payload struct {
	Aliases map[string]*domain.Alias     `yaml:"aliases,omitempty"`
	Envs    map[string]domain.Profile    `yaml:"envs,omitempty"`
	Hosts   map[string]domain.StringList `yaml:"hosts,omitempty"`
}

func PayloadFrom(f *config.File) Payload {
	return Payload{Aliases: f.Aliases, Envs: f.Envs, Hosts: f.Hosts}
}

func (p Payload) Encode() (string, error) {
	data, err := yaml.Marshal(p)
	return string(data), err
}

func DecodePayload(text string) (Payload, error) {
	var p Payload
	if err := yaml.Unmarshal([]byte(text), &p); err != nil {
		return p, err
	}
	if p.Aliases == nil {
		p.Aliases = map[string]*domain.Alias{}
	}
	return p, nil
}

func (p Payload) ApplyTo(f *config.File) {
	f.Aliases = p.Aliases
	f.Envs = p.Envs
	f.Hosts = p.Hosts
}
