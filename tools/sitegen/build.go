package main

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type NavItem struct {
	Title  string
	File   string
	Active bool
}

type PageData struct {
	Page        PageSpec
	Heading     string
	Content     template.HTML
	Headings    []Heading
	Nav         []NavItem
	Prev        *NavItem
	Next        *NavItem
	Canon       string
	EditURL     string
	IsHome      bool
	SiteURL     string
	RepoURL     string
	LinkedInURL string
}

var staticFiles = []string{"favicon.svg", "og-image.png", "robots.txt"}

func navFor(active PageSpec) []NavItem {
	var out []NavItem
	for _, p := range Pages {
		out = append(out, NavItem{Title: p.NavTitle, File: p.File(), Active: p.Slug == active.Slug})
	}
	return out
}

func Build(root, out string) ([]string, error) {
	layout, err := template.ParseFiles(filepath.Join(root, "website", "layout.tmpl"))
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return nil, err
	}
	var written []string
	for i, p := range Pages {
		source, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p.Source)))
		if err != nil {
			return nil, err
		}
		r, err := Render(source, p.Source)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p.Source, err)
		}
		heading := r.Title
		if heading == "" {
			heading = p.NavTitle
		}
		nav := navFor(p)
		data := PageData{
			Page:     p,
			Heading:  heading,
			Content:  template.HTML(r.HTML),
			Headings: r.Headings,
			Nav:      nav,
			Canon:    SiteURL + strings.TrimSuffix(p.File(), "index.html"),
			EditURL:  RepoURL + "/blob/main/" + p.Source,
			IsHome:   p.Slug == "",
			SiteURL:  SiteURL,
			RepoURL:  RepoURL,

			LinkedInURL: LinkedInURL,
		}
		if i > 0 {
			prev := nav[i-1]
			data.Prev = &prev
		}
		if i < len(nav)-1 {
			next := nav[i+1]
			data.Next = &next
		}
		var buf bytes.Buffer
		if err := layout.Execute(&buf, data); err != nil {
			return nil, fmt.Errorf("%s: %w", p.Source, err)
		}
		if err := os.WriteFile(filepath.Join(out, p.File()), buf.Bytes(), 0o644); err != nil {
			return nil, err
		}
		written = append(written, p.File())
	}
	for _, name := range staticFiles {
		data, err := os.ReadFile(filepath.Join(root, "website", name))
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(out, name), data, 0o644); err != nil {
			return nil, err
		}
	}
	if err := os.WriteFile(filepath.Join(out, "sitemap.xml"), Sitemap(), 0o644); err != nil {
		return nil, err
	}
	return written, nil
}

func Sitemap() []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, p := range Pages {
		priority := "0.8"
		if p.Slug == "" {
			priority = "1.0"
		}
		fmt.Fprintf(&b, "  <url><loc>%s%s</loc><changefreq>weekly</changefreq><priority>%s</priority></url>\n",
			SiteURL, strings.TrimSuffix(p.File(), "index.html"), priority)
	}
	b.WriteString("</urlset>\n")
	return []byte(b.String())
}
