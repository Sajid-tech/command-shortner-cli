package storage

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"sort"
	"strings"
	"time"
)

type HistoryEntry struct {
	Time       time.Time         `json:"time"`
	Name       string            `json:"name"`
	Kind       string            `json:"kind"`
	Command    string            `json:"command"`
	Args       []string          `json:"args,omitempty"`
	Values     map[string]string `json:"values,omitempty"`
	Env        string            `json:"env,omitempty"`
	Hosts      []string          `json:"hosts,omitempty"`
	Cwd        string            `json:"cwd,omitempty"`
	DurationMs int64             `json:"duration_ms"`
	ExitCode   int               `json:"exit_code"`
	LogFile    string            `json:"log_file,omitempty"`
}

func (h HistoryEntry) Duration() time.Duration { return time.Duration(h.DurationMs) * time.Millisecond }

const (
	maxHistory     = 2000
	historyMaxSize = 1_500_000
)

func AppendHistory(e HistoryEntry) error {
	if err := EnsureHome(); err != nil {
		return err
	}
	f, err := os.OpenFile(HistoryFile(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, PrivateFile)
	if err != nil {
		return err
	}
	GiveBackToSudoUser(HistoryFile())
	data, _ := json.Marshal(e)
	_, err = f.Write(append(data, '\n'))
	f.Close()
	if info, statErr := os.Stat(HistoryFile()); statErr == nil && info.Size() > historyMaxSize {
		TrimHistory(maxHistory / 2)
	}
	return err
}

func TrimHistory(keep int) {
	entries, err := ReadHistory()
	if err != nil || len(entries) <= keep {
		return
	}
	entries = entries[len(entries)-keep:]
	var b strings.Builder
	for _, e := range entries {
		data, _ := json.Marshal(e)
		b.Write(data)
		b.WriteByte('\n')
	}
	_ = WriteFileAtomic(HistoryFile(), []byte(b.String()), PrivateFile)
}

func ReadHistory() ([]HistoryEntry, error) {
	f, err := os.Open(HistoryFile())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []HistoryEntry
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 4*1024*1024)
	for sc.Scan() {
		var e HistoryEntry
		if json.Unmarshal(sc.Bytes(), &e) == nil {
			out = append(out, e)
		}
	}
	return out, sc.Err()
}

func LastRun() (HistoryEntry, bool) {
	entries, _ := ReadHistory()
	if len(entries) == 0 {
		return HistoryEntry{}, false
	}
	return entries[len(entries)-1], true
}

func LastFailed() (HistoryEntry, bool) {
	entries, _ := ReadHistory()
	for i := len(entries) - 1; i >= 0; i-- {
		if entries[i].ExitCode != 0 {
			return entries[i], true
		}
	}
	return HistoryEntry{}, false
}

func LastWithLog(name string) (HistoryEntry, bool) {
	entries, _ := ReadHistory()
	for i := len(entries) - 1; i >= 0; i-- {
		if entries[i].Name == name && entries[i].LogFile != "" {
			return entries[i], true
		}
	}
	return HistoryEntry{}, false
}

func TypicalDuration(name string, before time.Time) (time.Duration, bool) {
	entries, _ := ReadHistory()
	var durations []int64
	for i := len(entries) - 1; i >= 0 && len(durations) < 10; i-- {
		e := entries[i]
		if e.Name == name && e.ExitCode == 0 && e.Time.Before(before) && len(e.Hosts) == 0 {
			durations = append(durations, e.DurationMs)
		}
	}
	if len(durations) < 3 {
		return 0, false
	}
	sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
	return time.Duration(durations[len(durations)/2]) * time.Millisecond, true
}
