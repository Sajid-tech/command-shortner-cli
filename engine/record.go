package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/storage"
)

func (r *Runner) record(t Target, req Request, p *prepared, code int, dur time.Duration, start time.Time) {
	if req.NoPrompt && req.depth > 0 {
		return
	}
	cwd := p.cwd
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	_ = storage.AppendHistory(storage.HistoryEntry{
		Time:       start,
		Name:       t.StatKey(),
		Kind:       string(t.Kind),
		Command:    p.display,
		Args:       req.Extra,
		Values:     req.Values,
		Env:        req.Env,
		Hosts:      req.Hosts,
		Cwd:        cwd,
		DurationMs: dur.Milliseconds(),
		ExitCode:   code,
		LogFile:    p.logFile,
	})
	_, _, saved := r.WS.Lookup(t.Name)
	if t.Kind == KindTask || (t.Kind == KindAlias && saved) {
		r.mu.Lock()
		r.State.RecordRun(t.StatKey(), dur)
		_ = r.State.Save()
		r.mu.Unlock()
	}
}

func openLog(name string) (*os.File, string, error) {
	dir := storage.LogsDir()
	if err := os.MkdirAll(dir, storage.PrivateDir); err != nil {
		return nil, "", err
	}
	safe := strings.NewReplacer(":", "_", "/", "_", `\`, "_").Replace(name)
	path := filepath.Join(dir, fmt.Sprintf("%s-%s.log", safe, time.Now().Format("20060102-150405")))
	f, err := storage.CreatePrivate(path)
	if err != nil {
		return nil, "", err
	}
	cleanupLogs(dir, safe+"-", 20)
	return f, path, nil
}

func cleanupLogs(dir, prefix string, keep int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), prefix) {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for len(names) > keep {
		os.Remove(filepath.Join(dir, names[0]))
		names = names[1:]
	}
}
