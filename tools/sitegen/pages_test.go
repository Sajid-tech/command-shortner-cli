package main

import (
	"os"
	"path/filepath"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func TestPagesAreComplete(t *testing.T) {
	root := repoRoot(t)
	slugs := map[string]bool{}
	for _, p := range Pages {
		if slugs[p.Slug] {
			t.Errorf("duplicate page %q", p.Slug)
		}
		slugs[p.Slug] = true
		if p.NavTitle == "" || p.Title == "" || len(p.Description) < 40 {
			t.Errorf("%s needs a menu title, page title and description", p.Source)
		}
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(p.Source))); err != nil {
			t.Errorf("%s does not exist", p.Source)
		}
	}
	if Pages[0].File() != "index.html" || Pages[1].File() != "getting-started.html" {
		t.Fatal("file names")
	}
}

func TestEveryUserGuideIsOnTheSite(t *testing.T) {
	root := repoRoot(t)
	maintainerOnly := map[string]bool{"releasing.md": true, "seo.md": true}
	entries, _ := os.ReadDir(filepath.Join(root, "docs"))
	listed := pageBySource()
	for _, e := range entries {
		if filepath.Ext(e.Name()) != ".md" || maintainerOnly[e.Name()] {
			continue
		}
		if _, ok := listed["docs/"+e.Name()]; !ok {
			t.Errorf("docs/%s is not on the website: add it to Pages in tools/sitegen/pages.go", e.Name())
		}
	}
}
