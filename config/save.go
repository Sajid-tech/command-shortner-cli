package config

import (
	"fmt"

	"github.com/Sajid-tech/command-shortner-cli/storage"
)

func WriteFile(path string, f *File) error {
	data, err := Marshal(f)
	if err != nil {
		return err
	}
	return storage.WriteFileAtomic(path, data, storage.FileModeFor(path))
}

func (w *Workspace) Save(scope Scope) error {
	f, path := w.File(scope)
	if f == nil {
		return fmt.Errorf("no project file found (run \"boost init\" to create .boost.yaml)")
	}
	return WriteFile(path, f)
}
