package storage

import "time"

type WorkflowProgress struct {
	Done   []string  `json:"done"`
	Failed string    `json:"failed,omitempty"`
	At     time.Time `json:"at"`
}

func (s *State) SaveProgress(name string, done []string, failed string) {
	s.Workflows[name] = &WorkflowProgress{Done: done, Failed: failed, At: time.Now()}
}

func (s *State) Progress(name string) map[string]bool {
	out := map[string]bool{}
	if p, ok := s.Workflows[name]; ok {
		for _, d := range p.Done {
			out[d] = true
		}
	}
	return out
}

func (s *State) ClearProgress(name string) { delete(s.Workflows, name) }
