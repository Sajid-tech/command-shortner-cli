package stack

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/shell"
	"github.com/Sajid-tech/command-shortner-cli/storage"
)

type ProcInfo struct {
	PID     int       `json:"pid"`
	Started time.Time `json:"started"`
	Log     string    `json:"log"`
	Port    int       `json:"port,omitempty"`
}

type Registry struct {
	Project  string               `json:"project"`
	Services map[string]*ProcInfo `json:"services"`
}

type Stack struct {
	WS       *config.Workspace
	Shell    shell.Shell
	Services map[string]*domain.Service
	Dir      string
	key      string
}

func New(ws *config.Workspace) (*Stack, error) {
	services := ws.Stack()
	if len(services) == 0 {
		return nil, fmt.Errorf("no stack defined (add a \"stack:\" section to .boost.yaml)")
	}
	dir := ws.ProjectDir
	if dir == "" {
		dir, _ = os.Getwd()
	}
	sum := sha256.Sum256([]byte(dir))
	return &Stack{
		WS:       ws,
		Shell:    shell.Detect(ws.Settings().Shell),
		Services: services,
		Dir:      dir,
		key:      hex.EncodeToString(sum[:])[:12],
	}, nil
}

func (s *Stack) stateDir() string { return filepath.Join(storage.StackDir(), s.key) }

func (s *Stack) registryPath() string { return filepath.Join(s.stateDir(), "registry.json") }

func (s *Stack) LogPath(name string) string { return filepath.Join(s.stateDir(), name+".log") }

func (s *Stack) Load() *Registry {
	reg := &Registry{Project: s.Dir, Services: map[string]*ProcInfo{}}
	data, err := os.ReadFile(s.registryPath())
	if err == nil {
		_ = json.Unmarshal(data, reg)
	}
	if reg.Services == nil {
		reg.Services = map[string]*ProcInfo{}
	}
	return reg
}

func (s *Stack) save(reg *Registry) {
	data, _ := json.MarshalIndent(reg, "", "  ")
	_ = storage.WriteFileAtomic(s.registryPath(), data, storage.PrivateFile)
}

type Status struct {
	Name    string
	Running bool
	PID     int
	Uptime  time.Duration
	Port    int
}

func (s *Stack) Status() []Status {
	reg := s.Load()
	var out []Status
	for _, name := range config.SortedKeys(s.Services) {
		st := Status{Name: name, Port: s.Services[name].Port}
		if p, ok := reg.Services[name]; ok && p.Running() {
			st.Running = true
			st.PID = p.PID
			st.Uptime = time.Since(p.Started)
		}
		out = append(out, st)
	}
	return out
}

func (s *Stack) HasLog(name string) bool {
	_, err := os.Stat(s.LogPath(name))
	return err == nil
}

func (p *ProcInfo) Running() bool {
	if p == nil || shell.StartedBeforeBoot(p.Started) {
		return false
	}
	return shell.Alive(p.PID)
}
