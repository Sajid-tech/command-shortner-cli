package packs

import (
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/placeholder"
)

func TestPacks(t *testing.T) {
	all := All()
	if len(all) != 4 || all[0].Name != "docker" {
		t.Fatalf("%v", all)
	}
	for _, p := range all {
		if p.Desc == "" || len(p.Aliases) < 5 {
			t.Errorf("%s looks empty", p.Name)
		}
		for name, a := range p.Aliases {
			if err := domain.ValidateName(name); err != nil {
				t.Errorf("%s/%s: %v", p.Name, name, err)
			}
			if a.Desc == "" || a.Run.Default == "" {
				t.Errorf("%s/%s needs a command and description", p.Name, name)
			}
		}
	}
	git, ok := Get("git")
	if !ok || placeholder.Vars(git.Aliases["gco"].Run.Default)[0].Suggest == "" {
		t.Fatal("gco should offer a branch picker")
	}
	if _, ok := Get("nope"); ok {
		t.Fatal("missing pack")
	}
}
