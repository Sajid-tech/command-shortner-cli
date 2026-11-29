package storage

import (
	"encoding/json"
	"os"
	"sort"
	"time"
)

type State struct {
	Stats           map[string]*AliasStats       `json:"stats"`
	Trash           []TrashItem                  `json:"trash,omitempty"`
	Workflows       map[string]*WorkflowProgress `json:"workflows,omitempty"`
	LastUpdateCheck time.Time                    `json:"last_update_check,omitempty"`
	LatestVersion   string                       `json:"latest_version,omitempty"`
	LastSuggestTip  time.Time                    `json:"last_suggest_tip,omitempty"`
	LastSync        time.Time                    `json:"last_sync,omitempty"`
	Secrets         []string                     `json:"secrets,omitempty"`
	LastSeenVersion string                       `json:"last_seen_version,omitempty"`
	ShellSetup      string                       `json:"shell_setup,omitempty"`
	ShellFile       string                       `json:"shell_file,omitempty"`
}

func LoadState() *State {
	s := &State{}
	if data, err := os.ReadFile(StateFile()); err == nil {
		_ = json.Unmarshal(data, s)
	}
	if s.Stats == nil {
		s.Stats = map[string]*AliasStats{}
	}
	if s.Workflows == nil {
		s.Workflows = map[string]*WorkflowProgress{}
	}
	return s
}

func (s *State) Save() error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return WriteFileAtomic(StateFile(), data, PrivateFile)
}

func (s *State) AddSecretName(name string) {
	for _, n := range s.Secrets {
		if n == name {
			return
		}
	}
	s.Secrets = append(s.Secrets, name)
	sort.Strings(s.Secrets)
}

func (s *State) RemoveSecretName(name string) {
	out := s.Secrets[:0]
	for _, n := range s.Secrets {
		if n != name {
			out = append(out, n)
		}
	}
	s.Secrets = out
}
