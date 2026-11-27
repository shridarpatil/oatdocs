package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
)

// Site is a loaded config with its theme and Markdown renderer.
type Site struct {
	*Config
	theme themeFiles
	md    goldmark.Markdown
}

// Load reads the config (a docs dir or a site.json) and the theme.
func Load(path string) (*Site, error) {
	c, err := loadConfig(path)
	if err != nil {
		return nil, err
	}
	th, err := themeFS(c.Theme)
	if err != nil {
		return nil, err
	}
	return &Site{Config: c, theme: th, md: newMarkdown()}, nil
}

// Build renders the whole site into a temp dir beside Out and swaps it in
// only on success, so a failed build never leaves a half-written site (serve
// keeps serving the last good one).
func (s *Site) Build() error {
	tpl, err := template.ParseFS(s.theme, "layout.html")
	if err != nil {
		return fmt.Errorf("theme layout.html: %w", err)
	}
	pages, err := loadPages(s.md, s.Content, s.Base)
	if err != nil {
		return err
	}
	groups := s.Sidebar
	if len(groups) == 0 {
		groups = autoSidebar(s.Content, pages)
	} else if err := checkSidebar(groups, pages); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(s.Out), 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(s.Out), ".oatdocs-build-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	if err := s.writeSite(tmp, tpl, pages, groups); err != nil {
		return err
	}
	if err := os.RemoveAll(s.Out); err != nil {
		return err
	}
	return os.Rename(tmp, s.Out)
}

func (s *Site) writeSite(dir string, tpl *template.Template, pages map[string]*Page, groups []Group) error {
	base := pageData{Site: s.Config, Assets: s.Base + "/_oatdocs", Home: s.Base + "/"}
	if s.Public != "" {
		if _, err := os.Stat(filepath.Join(s.Public, "favicon.svg")); err == nil {
			base.Favicon = s.Base + "/favicon.svg"
		}
	}

	render := func(path string, d pageData) error {
		var buf bytes.Buffer
		if err := tpl.Execute(&buf, d); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		return writeFile(filepath.Join(dir, path), buf.Bytes())
	}

	order := readingOrder(groups, pages)
	for _, p := range pages {
		d := base
		d.Page, d.Nav = p, buildNav(groups, s.Base, p)
		for i, q := range order {
			if q != p {
				continue
			}
			if i > 0 {
				d.Prev = order[i-1]
			}
			if i < len(order)-1 {
				d.Next = order[i+1]
			}
		}
		out := filepath.Join(filepath.FromSlash(strings.TrimSuffix(strings.TrimPrefix(p.URL, s.Base), "/")), "index.html")
		if err := render(out, d); err != nil {
			return err
		}
	}

	nf := base
	nf.Nav = buildNav(groups, s.Base, nil)
	nf.Page = &Page{Title: "Not found", URL: s.Base + "/404.html",
		HTML: template.HTML(fmt.Sprintf(`<p>This page doesn't exist. <a href="%s">Go to the home page</a>.</p>`, template.HTMLEscapeString(base.Home)))}
	if err := render("404.html", nf); err != nil {
		return err
	}

	assets := filepath.Join(dir, "_oatdocs")
	if err := s.theme.writeTo(assets); err != nil {
		return err
	}
	css, err := chromaCSS()
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(assets, "chroma.css"), []byte(css)); err != nil {
		return err
	}
	if err := writeSearchIndex(filepath.Join(assets, "search.json"), pages); err != nil {
		return err
	}

	if s.Public != "" {
		if _, err := os.Stat(s.Public); err == nil {
			if err := os.CopyFS(dir, os.DirFS(s.Public)); err != nil {
				return fmt.Errorf("copying %s: %w", s.Public, err)
			}
		}
	}
	// GitHub Pages would otherwise run the output through Jekyll.
	return writeFile(filepath.Join(dir, ".nojekyll"), nil)
}

// writeSearchIndex writes what site.js searches: title, URL, headings and
// plain text of every page.
func writeSearchIndex(path string, pages map[string]*Page) error {
	type entry struct {
		Title    string   `json:"t"`
		URL      string   `json:"u"`
		Headings []string `json:"h"`
		Text     string   `json:"x"`
	}
	idx := make([]entry, 0, len(pages))
	for _, p := range pages {
		e := entry{Title: p.Title, URL: p.URL, Text: p.Text, Headings: []string{}}
		for _, h := range p.TOC {
			e.Headings = append(e.Headings, h.Text)
		}
		idx = append(idx, e)
	}
	sort.Slice(idx, func(i, j int) bool { return idx[i].URL < idx[j].URL })
	b, err := json.Marshal(idx)
	if err != nil {
		return err
	}
	return writeFile(path, b)
}
