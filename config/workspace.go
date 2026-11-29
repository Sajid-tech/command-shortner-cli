package config

import (
	"os"
	"path/filepath"

	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/storage"
)

type Scope string

const (
	ScopeGlobal  Scope = "global"
	ScopeProject Scope = "project"
)

func (s Scope) Label() string {
	if s == ScopeProject {
		return "project"
	}
	return "global"
}

type Entry struct {
	Name  string
	Alias *domain.Alias
	Scope Scope
}

type Workspace struct {
	Global      *File
	GlobalPath  string
	Project     *File
	ProjectPath string
	ProjectDir  string
	Migrated    *Migration
}

func (w *Workspace) File(scope Scope) (*File, string) {
	if scope == ScopeProject {
		return w.Project, w.ProjectPath
	}
	return w.Global, w.GlobalPath
}

func (w *Workspace) Lookup(name string) (*domain.Alias, Scope, bool) {
	if w.Project != nil {
		if a, ok := w.Project.Aliases[name]; ok {
			return a, ScopeProject, true
		}
	}
	if a, ok := w.Global.Aliases[name]; ok {
		return a, ScopeGlobal, true
	}
	return nil, "", false
}

func (w *Workspace) LookupIn(name string, scope Scope) (*domain.Alias, bool) {
	f, _ := w.File(scope)
	if f == nil {
		return nil, false
	}
	a, ok := f.Aliases[name]
	return a, ok
}

func (w *Workspace) Entries() []Entry {
	var out []Entry
	seen := map[string]bool{}
	if w.Project != nil {
		for _, name := range SortedKeys(w.Project.Aliases) {
			out = append(out, Entry{Name: name, Alias: w.Project.Aliases[name], Scope: ScopeProject})
			seen[name] = true
		}
	}
	for _, name := range SortedKeys(w.Global.Aliases) {
		if !seen[name] {
			out = append(out, Entry{Name: name, Alias: w.Global.Aliases[name], Scope: ScopeGlobal})
		}
	}
	return out
}

func (w *Workspace) Names() []string {
	var out []string
	for _, e := range w.Entries() {
		out = append(out, e.Name)
	}
	return out
}

func (w *Workspace) Settings() domain.Settings { return w.Global.Settings }

func (w *Workspace) Profile(name string) (domain.Profile, bool) {
	if w.Project != nil {
		if p, ok := w.Project.Envs[name]; ok {
			return p, true
		}
	}
	p, ok := w.Global.Envs[name]
	return p, ok
}

func (w *Workspace) ProfileNames() []string {
	set := map[string]bool{}
	for k := range w.Global.Envs {
		set[k] = true
	}
	if w.Project != nil {
		for k := range w.Project.Envs {
			set[k] = true
		}
	}
	return SortedKeys(set)
}

func (w *Workspace) Hosts() map[string]domain.StringList {
	out := map[string]domain.StringList{}
	for k, v := range w.Global.Hosts {
		out[k] = v
	}
	if w.Project != nil {
		for k, v := range w.Project.Hosts {
			out[k] = v
		}
	}
	return out
}

func (w *Workspace) Stack() map[string]*domain.Service {
	if w.Project != nil && len(w.Project.Stack) > 0 {
		return w.Project.Stack
	}
	return w.Global.Stack
}

func (w *Workspace) Setup() *domain.Setup {
	if w.Project != nil && w.Project.Setup != nil {
		return w.Project.Setup
	}
	return w.Global.Setup
}

func (w *Workspace) AgentAllowed() map[string]bool {
	out := map[string]bool{}
	for _, e := range w.Entries() {
		if e.Alias.Agent {
			out[e.Name] = true
		}
	}
	for _, f := range []*File{w.Global, w.Project} {
		if f != nil && f.MCP != nil {
			for _, n := range f.MCP.Allow {
				out[n] = true
			}
		}
	}
	return out
}

func (w *Workspace) BaseDir(scope Scope) string {
	if scope == ScopeProject && w.ProjectDir != "" {
		return w.ProjectDir
	}
	cwd, _ := os.Getwd()
	return cwd
}

func (w *Workspace) ResolveCwd(a *domain.Alias, scope Scope) string {
	if a.Cwd == "" {
		if scope == ScopeProject {
			return w.ProjectDir
		}
		return ""
	}
	dir := storage.ExpandHome(a.Cwd)
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(w.BaseDir(scope), dir)
	}
	return dir
}
