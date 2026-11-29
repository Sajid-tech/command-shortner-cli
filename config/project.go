package config

import (
	"os"
	"path/filepath"

	"github.com/Sajid-tech/command-shortner-cli/storage"
)

var ProjectFileNames = []string{".boost.yaml", ".boost.yml"}

func FindProjectFile(dir string) string {
	if os.Getenv("BOOST_NO_PROJECT") != "" {
		return ""
	}
	home, _ := os.UserHomeDir()
	globalDir := storage.Home()
	for {
		for _, name := range ProjectFileNames {
			p := filepath.Join(dir, name)
			if info, err := os.Stat(p); err == nil && !info.IsDir() && filepath.Dir(p) != globalDir {
				return p
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir || dir == home {
			return ""
		}
		dir = parent
	}
}

func ProjectFileIn(dir string) string {
	for _, name := range ProjectFileNames {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}
