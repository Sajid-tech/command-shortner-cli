package stack

import (
	"fmt"
	"path/filepath"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/storage"
)

func (s *Stack) Order(only []string) ([]string, error) {
	want := map[string]bool{}
	if len(only) == 0 {
		for name := range s.Services {
			want[name] = true
		}
	}
	var visit func(name string, chain map[string]bool) error
	visit = func(name string, chain map[string]bool) error {
		svc, ok := s.Services[name]
		if !ok {
			return fmt.Errorf("unknown service %q (available: %v)", name, config.SortedKeys(s.Services))
		}
		if chain[name] {
			return fmt.Errorf("services wait for each other in a loop (%s)", name)
		}
		want[name] = true
		chain[name] = true
		for _, dep := range svc.WaitFor {
			if err := visit(dep, chain); err != nil {
				return err
			}
		}
		delete(chain, name)
		return nil
	}
	for _, name := range only {
		if err := visit(name, map[string]bool{}); err != nil {
			return nil, err
		}
	}
	var order []string
	placed := map[string]bool{}
	names := config.SortedKeys(s.Services)
	for len(placed) < len(want) {
		progress := false
		for _, name := range names {
			if !want[name] || placed[name] {
				continue
			}
			ready := true
			for _, dep := range s.Services[name].WaitFor {
				if _, ok := s.Services[dep]; !ok {
					return nil, fmt.Errorf("%s waits for unknown service %q", name, dep)
				}
				if !placed[dep] {
					ready = false
				}
			}
			if ready {
				order = append(order, name)
				placed[name] = true
				progress = true
			}
		}
		if !progress {
			return nil, fmt.Errorf("services wait for each other in a loop")
		}
	}
	return order, nil
}

func (s *Stack) serviceDir(svc *domain.Service) string {
	if svc.Cwd == "" {
		return s.Dir
	}
	dir := storage.ExpandHome(svc.Cwd)
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(s.Dir, dir)
	}
	return dir
}
