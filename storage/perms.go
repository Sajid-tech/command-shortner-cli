package storage

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	PrivateFile os.FileMode = 0o600
	PrivateDir  os.FileMode = 0o700
	SharedFile  os.FileMode = 0o644
	SharedDir   os.FileMode = 0o750
)

func IsPrivate(path string) bool {
	home, err := filepath.Abs(Home())
	if err != nil {
		return false
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	return abs == home || strings.HasPrefix(abs, home+string(filepath.Separator))
}

func DirModeFor(path string) os.FileMode {
	if IsPrivate(path) {
		return PrivateDir
	}
	return SharedDir
}

func FileModeFor(path string) os.FileMode {
	if IsPrivate(path) {
		return PrivateFile
	}
	return SharedFile
}

func CreatePrivate(path string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), PrivateDir); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, PrivateFile)
	if err == nil {
		GiveBackToSudoUser(path)
	}
	return f, err
}
