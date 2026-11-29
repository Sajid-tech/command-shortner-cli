package domain

import "strings"

type Profile struct {
	Vars    map[string]string `yaml:"vars,omitempty"`
	Confirm bool              `yaml:"confirm,omitempty"`
}

func IsProductionName(name string) bool {
	switch strings.ToLower(name) {
	case "prod", "production", "live":
		return true
	}
	return false
}

func (p Profile) NeedsConfirm(name string) bool {
	return p.Confirm || IsProductionName(name)
}
