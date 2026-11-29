package main

import (
	"strings"
	"testing"
)

func TestRewriteLink(t *testing.T) {
	cases := map[[2]string]string{
		{"configuration.md#envs", "docs/workflows.md"}:   "configuration.html#envs",
		{"stack.md", "docs/configuration.md"}:            "stack.html",
		{"../docs/safety.md", "website/home.md"}:         "safety.html",
		{"../README.md#all-commands", "website/home.md"}: RepoURL + "#all-commands",
		{"../README.md", "docs/x.md"}:                    RepoURL + "#readme",
		{"../npm/metadata.json", "docs/seo.md"}:          RepoURL + "/blob/main/npm/metadata.json",
		{"../examples/", "docs/x.md"}:                    RepoURL + "/tree/main/examples",
		{"releasing.md", "docs/getting-started.md"}:      RepoURL + "/blob/main/docs/releasing.md",
		{"https://example.com/a.md", "docs/x.md"}:        "https://example.com/a.md",
		{"#local", "docs/x.md"}:                          "#local",
		{"mailto:me@example.com", "docs/x.md"}:           "mailto:me@example.com",
	}
	for in, want := range cases {
		if got := RewriteLink(in[0], in[1]); got != want {
			t.Errorf("%v: got %q want %q", in, got, want)
		}
	}
}

func TestRenderTitleHeadingsAndLinks(t *testing.T) {
	src := []byte("# Guide title\n\nIntro with a [link](stack.md).\n\n## First part\n\ntext\n\n### Detail `code`\n\n## Second part\n\n| a | b |\n| --- | --- |\n| 1 | 2 |\n")
	r, err := Render(src, "docs/workflows.md")
	if err != nil {
		t.Fatal(err)
	}
	if r.Title != "Guide title" {
		t.Fatal(r.Title)
	}
	if strings.Contains(r.HTML, "<h1") {
		t.Fatal("the page title is shown by the layout, not twice")
	}
	if !strings.Contains(r.HTML, `href="stack.html"`) || !strings.Contains(r.HTML, "<table>") {
		t.Fatal(r.HTML)
	}
	want := []Heading{{"first-part", "First part", 2}, {"detail-code", "Detail code", 3}, {"second-part", "Second part", 2}}
	if len(r.Headings) != len(want) {
		t.Fatalf("%+v", r.Headings)
	}
	for i, h := range want {
		if r.Headings[i] != h {
			t.Errorf("heading %d: %+v want %+v", i, r.Headings[i], h)
		}
		if !strings.Contains(r.HTML, `id="`+h.ID+`"`) {
			t.Errorf("missing anchor %s", h.ID)
		}
	}
}

func TestRenderEscapesHTML(t *testing.T) {
	r, _ := Render([]byte("# T\n\n<script>alert(1)</script>\n\nUse `{{name}}` here.\n"), "docs/x.md")
	if strings.Contains(r.HTML, "<script>") {
		t.Fatal("raw HTML in guides must not be passed through")
	}
	if !strings.Contains(r.HTML, "{{name}}") {
		t.Fatal(r.HTML)
	}
}
