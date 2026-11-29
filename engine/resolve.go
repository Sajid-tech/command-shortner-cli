package engine

import (
	"os"

	"github.com/Sajid-tech/command-shortner-cli/placeholder"
	"github.com/Sajid-tech/command-shortner-cli/tasks"
)

func (r *Runner) Tasks() []tasks.Task {
	if !r.loaded {
		cwd, _ := os.Getwd()
		stop := r.WS.ProjectDir
		if stop == "" {
			stop = cwd
		}
		r.tasks, _ = tasks.DetectUp(cwd, stop)
		r.loaded = true
	}
	return r.tasks
}

func (r *Runner) Resolve(name string) (Target, error) {
	if a, scope, ok := r.WS.Lookup(name); ok {
		return Target{Kind: KindAlias, Name: name, Alias: a, Scope: scope}, nil
	}
	if t, ok := tasks.Find(r.Tasks(), name); ok {
		return Target{Kind: KindTask, Name: name, Task: t}, nil
	}
	return Target{}, NotFoundError{Name: name}
}

func (r *Runner) KnownHosts() map[string]bool {
	out := map[string]bool{}
	for k := range r.WS.Hosts() {
		out[k] = true
	}
	return out
}

func (r *Runner) VarNames(t Target) map[string]bool {
	out := map[string]bool{}
	if t.Kind == KindAlias && t.Alias.IsWorkflow() {
		for _, step := range t.Alias.Steps {
			for _, name := range step {
				if st, err := r.Resolve(name); err == nil && st.Kind == KindAlias && !st.Alias.IsWorkflow() {
					for _, v := range placeholder.Vars(st.Alias.Run.Current()) {
						out[v.Name] = true
					}
				}
			}
		}
		return out
	}
	for _, v := range placeholder.Vars(t.Template(false)) {
		out[v.Name] = true
	}
	return out
}
