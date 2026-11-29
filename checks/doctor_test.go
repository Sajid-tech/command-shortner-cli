package checks

import (
	"os"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/domain"
)

func TestDoctor(t *testing.T) {
	fakeTools(t, map[string]string{"node": "22.0.0", "git": "2.43.0"}, nil)
	dir := t.TempDir()
	os.WriteFile(dir+"/.env", nil, 0o644)
	t.Setenv("DATABASE_URL", "x")
	res := Doctor(domain.Checks{
		{Key: "node", Value: []string{">=20"}},
		{Key: "git", Value: nil},
		{Key: "files", Value: []string{".env", "missing.json"}},
		{Key: "env", Value: []string{"DATABASE_URL"}},
		{Key: "tools", Value: []string{"node >=24"}},
	}, dir)
	if len(res) != 6 {
		t.Fatalf("%+v", res)
	}
	want := []bool{true, true, true, false, true, false}
	for i, w := range want {
		if res[i].OK != w {
			t.Errorf("check %d (%s): %+v", i, res[i].Name, res[i])
		}
	}
}
