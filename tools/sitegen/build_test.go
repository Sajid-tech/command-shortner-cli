package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	hrefPattern = regexp.MustCompile(`href="([^"]+)"`)
	idPattern   = regexp.MustCompile(`id="([^"]+)"`)
)

func buildSite(t *testing.T) (string, map[string]string) {
	t.Helper()
	out := t.TempDir()
	files, err := Build(repoRoot(t), out)
	if err != nil {
		t.Fatal(err)
	}
	pages := map[string]string{}
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(out, f))
		if err != nil {
			t.Fatal(err)
		}
		pages[f] = string(data)
	}
	return out, pages
}

func TestBuildWritesEveryPage(t *testing.T) {
	out, pages := buildSite(t)
	if len(pages) != len(Pages) {
		t.Fatalf("%d pages", len(pages))
	}
	for _, f := range []string{"favicon.svg", "og-image.png", "robots.txt", "sitemap.xml"} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	sitemap, _ := os.ReadFile(filepath.Join(out, "sitemap.xml"))
	for _, p := range Pages {
		if !strings.Contains(string(sitemap), SiteURL+strings.TrimSuffix(p.File(), "index.html")+"<") {
			t.Errorf("sitemap misses %s", p.File())
		}
	}
}

func TestLayoutParts(t *testing.T) {
	_, pages := buildSite(t)
	cfg := pages["configuration.html"]
	for _, want := range []string{
		`<title>boost configuration reference</title>`,
		`<link rel="canonical" href="` + SiteURL + `configuration.html">`,
		`<a href="configuration.html" class="active" aria-current="page">Configuration</a>`,
		`<p class="label">On this page</p>`,
		`<a href="#envs">envs</a>`,
		`Edit this page on GitHub`,
		`<a href="` + LinkedInURL + `" target="_blank" rel="noopener noreferrer">LinkedIn</a>`,
		`<small>Previous</small>Getting started`,
		`<small>Next</small>Workflows`,
	} {
		if !strings.Contains(cfg, want) {
			t.Errorf("configuration.html is missing %q", want)
		}
	}
	home := pages["index.html"]
	if !strings.Contains(home, `"@type": "FAQPage"`) || !strings.Contains(home, `<link rel="canonical" href="`+SiteURL+`">`) {
		t.Fatal("home page keeps its search data")
	}
	if strings.Contains(cfg, "FAQPage") {
		t.Fatal("FAQ data belongs on the home page only")
	}
	if strings.Contains(home, "<small>Previous</small>") {
		t.Fatal("the first page has no previous link")
	}
}

func TestNoBrokenInternalLinks(t *testing.T) {
	_, pages := buildSite(t)
	ids := map[string]map[string]bool{}
	for name, html := range pages {
		ids[name] = map[string]bool{}
		for _, m := range idPattern.FindAllStringSubmatch(html, -1) {
			ids[name][m[1]] = true
		}
	}
	for name, html := range pages {
		for _, m := range hrefPattern.FindAllStringSubmatch(html, -1) {
			href := m[1]
			if strings.Contains(href, "://") || strings.HasPrefix(href, "mailto:") || strings.HasSuffix(href, ".svg") {
				continue
			}
			file, frag, _ := strings.Cut(href, "#")
			if file == "" {
				file = name
			}
			anchors, ok := ids[file]
			if !ok {
				t.Errorf("%s links to missing page %q", name, href)
				continue
			}
			if frag != "" && !anchors[frag] {
				t.Errorf("%s links to missing section %q", name, href)
			}
		}
	}
}
