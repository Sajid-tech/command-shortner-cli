package main

import (
	"bytes"
	"path"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

type Heading struct {
	ID    string
	Text  string
	Level int
}

type Rendered struct {
	Title    string
	HTML     string
	Headings []Heading
}

var md = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
)

func nodeText(n ast.Node, source []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(child ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch t := child.(type) {
		case *ast.Text:
			b.Write(t.Segment.Value(source))
			if t.SoftLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.String:
			b.Write(t.Value)
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(b.String())
}

func RewriteLink(dest, sourceFile string) string {
	if dest == "" || strings.HasPrefix(dest, "#") || strings.Contains(dest, "://") || strings.HasPrefix(dest, "mailto:") {
		return dest
	}
	target, fragment, _ := strings.Cut(dest, "#")
	if fragment != "" {
		fragment = "#" + fragment
	}
	resolved := path.Clean(path.Join(path.Dir(sourceFile), target))
	if page, ok := pageBySource()[resolved]; ok {
		return page.File() + fragment
	}
	if resolved == "README.md" {
		if fragment == "" {
			fragment = "#readme"
		}
		return RepoURL + fragment
	}
	kind := "blob"
	if strings.HasSuffix(target, "/") || path.Ext(resolved) == "" {
		kind = "tree"
	}
	return RepoURL + "/" + kind + "/main/" + resolved + fragment
}

func Render(source []byte, sourceFile string) (Rendered, error) {
	doc := md.Parser().Parse(text.NewReader(source))
	var out Rendered
	var firstH1 ast.Node
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch node := n.(type) {
		case *ast.Heading:
			title := nodeText(node, source)
			if node.Level == 1 && firstH1 == nil {
				firstH1 = node
				out.Title = title
				return ast.WalkSkipChildren, nil
			}
			if node.Level == 2 || node.Level == 3 {
				id := ""
				if v, ok := node.AttributeString("id"); ok {
					if b, ok := v.([]byte); ok {
						id = string(b)
					}
				}
				out.Headings = append(out.Headings, Heading{ID: id, Text: title, Level: node.Level})
			}
		case *ast.Link:
			node.Destination = []byte(RewriteLink(string(node.Destination), sourceFile))
		}
		return ast.WalkContinue, nil
	})
	if firstH1 != nil {
		firstH1.Parent().RemoveChild(firstH1.Parent(), firstH1)
	}
	var buf bytes.Buffer
	if err := md.Renderer().Render(&buf, source, doc); err != nil {
		return Rendered{}, err
	}
	out.HTML = buf.String()
	return out, nil
}
