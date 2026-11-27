package main

import (
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
)

// Page is one rendered Markdown file.
type Page struct {
	Slug        string // path under content without extension; "a/index" folds to "a"
	URL         string
	Title       string
	Description string
	Label       string // sidebar text (front matter `label`), "" means Title
	Order       int    // sidebar position (front matter `order`)
	hasOrder    bool   // pages without an order sort after those with one
	HTML        template.HTML
	TOC         []Heading
	Text        string
	Src         string // path relative to the content dir, for error messages
}

// navLabel is the page's sidebar text.
func (p *Page) navLabel() string {
	if p.Label != "" {
		return p.Label
	}
	return p.Title
}

// pageURL maps a slug to its URL: "index" is the site root, every other page
// is a directory so it works on static hosts without rewrites.
func pageURL(base, slug string) string {
	if slug == "index" {
		return base + "/"
	}
	return base + "/" + slug + "/"
}

// loadPages renders every .md/.mdx file under contentDir.
func loadPages(md goldmark.Markdown, contentDir, base string) (map[string]*Page, error) {
	if fi, err := os.Stat(contentDir); err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("content folder %s not found", contentDir)
	}

	pages := map[string]*Page{}
	err := filepath.WalkDir(contentDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		ext := filepath.Ext(path)
		if ext != ".md" && ext != ".mdx" {
			return nil
		}
		rel, err := filepath.Rel(contentDir, path)
		if err != nil {
			return err
		}
		slug := filepath.ToSlash(strings.TrimSuffix(rel, ext))
		if s, ok := strings.CutSuffix(slug, "/index"); ok {
			slug = s
		}
		if prev := pages[slug]; prev != nil {
			return fmt.Errorf("%s and %s both map to %s", prev.Src, rel, pageURL(base, slug))
		}

		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		meta, body := frontMatter(string(b))
		p := &Page{
			Slug: slug, URL: pageURL(base, slug), Src: rel,
			Title: meta["title"], Description: meta["description"], Label: meta["label"],
		}
		if p.Title == "" {
			p.Title = humanize(filepath.Base(slug))
		}
		if o := meta["order"]; o != "" {
			p.hasOrder = true
			if p.Order, err = strconv.Atoi(o); err != nil {
				return fmt.Errorf("%s: order %q is not a whole number", rel, o)
			}
		}

		r, err := renderMarkdown(md, body, ext == ".mdx")
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		p.HTML, p.TOC, p.Text = template.HTML(r.HTML), r.TOC, r.Text
		pages[slug] = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return pages, nil
}
