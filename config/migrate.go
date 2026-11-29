package config

import (
	"encoding/json"
	"os"

	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/storage"
)

type Migration struct {
	From    string
	Aliases int
	Stats   map[string]int
}

type legacyConfig struct {
	Commands map[string]string `json:"commands"`
	Stats    map[string]int    `json:"stats"`
	Settings struct {
		ShellOverride string `json:"shellOverride"`
	} `json:"settings"`
}

func MigrateLegacy(into *File) (*Migration, bool) {
	for _, p := range storage.LegacyConfigFiles() {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		m, ok := MigrateLegacyData(data, into)
		if !ok {
			continue
		}
		m.From = p
		return m, true
	}
	return nil, false
}

func MigrateLegacyData(data []byte, into *File) (*Migration, bool) {
	var legacy legacyConfig
	if err := json.Unmarshal(data, &legacy); err != nil {
		return nil, false
	}
	into.ensure()
	count := 0
	for name, cmd := range legacy.Commands {
		if domain.ValidateName(name) != nil || cmd == "" {
			continue
		}
		into.Aliases[name] = domain.NewAlias(cmd)
		count++
	}
	if legacy.Settings.ShellOverride != "" {
		into.Settings.Shell = legacy.Settings.ShellOverride
	}
	return &Migration{Aliases: count, Stats: legacy.Stats}, true
}
