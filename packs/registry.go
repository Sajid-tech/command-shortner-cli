package packs

import (
	"sort"

	"github.com/Sajid-tech/command-shortner-cli/domain"
)

type Pack struct {
	Name    string
	Desc    string
	Aliases map[string]*domain.Alias
}

func a(cmd, desc string) *domain.Alias {
	return &domain.Alias{Run: domain.RunSpec{Default: cmd}, Desc: desc}
}

func All() []Pack {
	out := []Pack{gitPack, dockerPack, npmPack, k8sPack}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func Get(name string) (Pack, bool) {
	for _, p := range All() {
		if p.Name == name {
			return p, true
		}
	}
	return Pack{}, false
}
