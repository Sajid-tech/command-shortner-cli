package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Sajid-tech/command-shortner-cli/storage"
)

func Load() (*Workspace, error) {
	cwd, _ := os.Getwd()
	return LoadFrom(cwd)
}

func LoadFrom(dir string) (*Workspace, error) {
	ws := &Workspace{GlobalPath: storage.ConfigFile()}
	global, err := ReadFile(ws.GlobalPath)
	switch {
	case errors.Is(err, os.ErrNotExist):
		global = &File{}
		global.ensure()
		ws.Global = global
		if m, ok := MigrateLegacy(global); ok {
			ws.Migrated = m
			if err := ws.Save(ScopeGlobal); err != nil {
				return nil, err
			}
		}
	case err != nil:
		return nil, err
	}
	ws.Global = global

	if p := FindProjectFile(dir); p != "" {
		project, err := ReadFile(p)
		if err != nil {
			return nil, err
		}
		ws.Project = project
		ws.ProjectPath = p
		ws.ProjectDir = filepath.Dir(p)
	}
	return ws, nil
}

func ReadFile(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}
