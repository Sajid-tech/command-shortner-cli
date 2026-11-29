package domain

type Settings struct {
	Shell       string `yaml:"shell,omitempty"`
	Editor      string `yaml:"editor,omitempty"`
	NotifyAfter int    `yaml:"notify_after,omitempty"`
	UpdateCheck *bool  `yaml:"update_check,omitempty"`
	Safety      *bool  `yaml:"safety,omitempty"`
	AIModel     string `yaml:"ai_model,omitempty"`
	GistID      string `yaml:"gist_id,omitempty"`
}

func (s Settings) IsZero() bool { return s == Settings{} }

func (s Settings) UpdateCheckEnabled() bool { return s.UpdateCheck == nil || *s.UpdateCheck }

func (s Settings) SafetyEnabled() bool { return s.Safety == nil || *s.Safety }

func (s Settings) NotifyAfterSeconds() int {
	if s.NotifyAfter == 0 {
		return 30
	}
	return s.NotifyAfter
}
