package transfer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/domain"
)

func entries() []config.Entry {
	return []config.Entry{
		{Name: "gs", Alias: domain.NewAlias("git status")},
		{Name: "deploy", Alias: &domain.Alias{Run: domain.RunSpec{Default: "./d.sh"}, Desc: "Deploy", Tags: domain.StringList{"ops"}}},
		{Name: "release", Alias: &domain.Alias{Steps: []domain.Step{{"a", "b"}, {"c"}}}},
	}
}

func TestExportAndImportRoundTrip(t *testing.T) {
	data, err := Export(entries())
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	json.Unmarshal(data, &raw)
	if raw["version"].(float64) != ExportVersion || raw["aliases"].(map[string]any)["gs"] != "git status" {
		t.Fatalf("%s", data)
	}
	p := filepath.Join(t.TempDir(), "out.json")
	os.WriteFile(p, data, 0o644)
	parsed, err := ParseFile(p)
	if err != nil || len(parsed.Aliases) != 3 {
		t.Fatal(parsed, err)
	}
	if parsed.Aliases["deploy"].Desc != "Deploy" || !parsed.Aliases["release"].IsWorkflow() {
		t.Fatalf("%+v", parsed.Aliases)
	}
}

func TestExportLegacy(t *testing.T) {
	data, _ := ExportLegacy(entries())
	if !strings.Contains(string(data), `"gs": "git status"`) || strings.Contains(string(data), "release") {
		t.Fatalf("%s", data)
	}
}
