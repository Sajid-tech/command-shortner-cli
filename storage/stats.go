package storage

import "time"

type AliasStats struct {
	Runs     int       `json:"runs"`
	LastUsed time.Time `json:"last_used,omitempty"`
	TotalMs  int64     `json:"total_ms,omitempty"`
	Created  time.Time `json:"created,omitempty"`
}

func (a *AliasStats) Average() time.Duration {
	if a.Runs == 0 {
		return 0
	}
	return time.Duration(a.TotalMs/int64(a.Runs)) * time.Millisecond
}

func (s *State) Stat(name string) *AliasStats {
	st, ok := s.Stats[name]
	if !ok {
		st = &AliasStats{}
		s.Stats[name] = st
	}
	return st
}

func (s *State) MarkCreated(name string) {
	st := s.Stat(name)
	if st.Created.IsZero() {
		st.Created = time.Now()
	}
}

func (s *State) RecordRun(name string, d time.Duration) {
	st := s.Stat(name)
	st.Runs++
	st.LastUsed = time.Now()
	st.TotalMs += d.Milliseconds()
}

func (s *State) Rename(oldName, newName string) {
	if st, ok := s.Stats[oldName]; ok {
		s.Stats[newName] = st
		delete(s.Stats, oldName)
	}
}

func (s *State) Unused(names []string, cutoff time.Time) []string {
	var out []string
	for _, n := range names {
		st := s.Stat(n)
		if !st.LastUsed.IsZero() && st.LastUsed.Before(cutoff) {
			out = append(out, n)
		} else if st.LastUsed.IsZero() && !st.Created.IsZero() && st.Created.Before(cutoff) {
			out = append(out, n)
		}
	}
	return out
}
