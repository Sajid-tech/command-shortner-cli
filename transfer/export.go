package transfer

import (
	"encoding/json"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/domain"
	"gopkg.in/yaml.v3"
)

const ExportVersion = 3

type exportFile struct {
	Version int                  `json:"version"`
	Tool    string               `json:"tool"`
	Aliases map[string]jsonAlias `json:"aliases"`
}

type jsonAlias struct {
	alias *domain.Alias
}

func (j jsonAlias) MarshalJSON() ([]byte, error) {
	if j.alias.Summary() == j.alias.Run.Default && !needsObject(j.alias) {
		return json.Marshal(j.alias.Run.Default)
	}
	data, err := yaml.Marshal(j.alias)
	if err != nil {
		return nil, err
	}
	var generic any
	if err := yaml.Unmarshal(data, &generic); err != nil {
		return nil, err
	}
	return json.Marshal(generic)
}

func needsObject(a *domain.Alias) bool {
	data, _ := yaml.Marshal(a)
	var s string
	return yaml.Unmarshal(data, &s) != nil
}

func Export(entries []config.Entry) ([]byte, error) {
	out := exportFile{Version: ExportVersion, Tool: "boost", Aliases: map[string]jsonAlias{}}
	for _, e := range entries {
		out.Aliases[e.Name] = jsonAlias{alias: e.Alias}
	}
	return json.MarshalIndent(out, "", "  ")
}

func ExportLegacy(entries []config.Entry) ([]byte, error) {
	out := map[string]string{}
	for _, e := range entries {
		if cmd := e.Alias.Run.Current(); cmd != "" && !e.Alias.IsWorkflow() {
			out[e.Name] = cmd
		}
	}
	return json.MarshalIndent(out, "", "  ")
}
