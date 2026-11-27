package main

import (
	"bytes"
	"html/template"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestThemeOverlay(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"custom.css": "X", "extra.css": "Y"})
	th, err := themeFS(dir)
	if err != nil {
		t.Fatal(err)
	}
	def, err := themeFS("")
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := fs.ReadFile(th, "custom.css"); string(b) != "X" {
		t.Errorf("custom.css = %q, want override", b)
	}
	if b, _ := fs.ReadFile(th, "extra.css"); string(b) != "Y" {
		t.Errorf("extra.css not added")
	}
	a, _ := fs.ReadFile(th, "layout.html")
	b, _ := fs.ReadFile(def, "layout.html")
	if len(a) == 0 || !bytes.Equal(a, b) {
		t.Errorf("layout.html not inherited from default")
	}
	for _, f := range []string{"style.css", "site.js", "oat.min.css", "oat.min.js"} {
		if _, err := fs.Stat(th, f); err != nil {
			t.Errorf("%s missing: %v", f, err)
		}
	}
}

func TestThemeMissingDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nope")
	if _, err := themeFS(dir); err == nil || !strings.Contains(err.Error(), dir) {
		t.Fatalf("err = %v, want one naming %s", err, dir)
	}
}

func TestLayoutContract(t *testing.T) {
	th, err := themeFS("")
	if err != nil {
		t.Fatal(err)
	}
	tpl, err := template.ParseFS(th, "layout.html")
	if err != nil {
		t.Fatal(err)
	}
	cur := &Page{Slug: "guide/start", URL: "/b/guide/start/", Title: "Start here", Description: "Lead",
		HTML: "<p>Body</p>", TOC: []Heading{{"one", "One", 2}, {"two", "Two", 3}}}
	next := &Page{Slug: "guide/next", URL: "/b/guide/next/", Title: "Next page"}
	full := pageData{
		Site: &Config{Title: "Proj", Base: "/b", Repo: "https://example.com/repo"},
		Page: cur,
		Nav: []navGroup{
			{Items: []navItem{{Label: "Home", URL: "/b/"}}},
			{Label: "Guide", Open: true, Items: []navItem{{Label: "Start here", URL: "/b/guide/start/", Current: true}}},
		},
		Next: next, Assets: "/b/_oatdocs", Home: "/b/", Favicon: "/b/favicon.svg",
		CSS:    []string{"/b/_oatdocs/css/1/theme.css"},
		OatCSS: oatAsset{URL: "/b/_oatdocs/oat.min.css"}, OatJS: oatAsset{URL: "/b/_oatdocs/oat.min.js"},
		Preset: "/b/_oatdocs/preset.css",
	}
	var out bytes.Buffer
	if err := tpl.Execute(&out, full); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Start here", `aria-current="page"`, "Next page", `href="/b/_oatdocs/oat.min.css"`,
		`href="#one"`, "<p>Body</p>", `href="/b/favicon.svg"`, "https://example.com/repo",
		`href="/b/_oatdocs/css/1/theme.css"`, `href="/b/_oatdocs/preset.css"`, `src="/b/_oatdocs/oat.min.js"`} {
		if !strings.Contains(out.String(), s) {
			t.Errorf("layout output missing %q", s)
		}
	}

	bare := full
	bare.Page = &Page{Title: "Bare", URL: "/b/x/"}
	bare.Next, bare.Favicon, bare.Site = nil, "", &Config{Title: "Proj"}
	out.Reset()
	if err := tpl.Execute(&out, bare); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "favicon") {
		t.Errorf("favicon link rendered without a favicon")
	}
}

// The theme toggle and menu button use inline SVG, not text glyphs like ◐ or
// ☰, whose look depends on the visitor's installed fonts.
func TestLayoutIconsAreSVG(t *testing.T) {
	th, err := themeFS("")
	if err != nil {
		t.Fatal(err)
	}
	layout := string(th["layout.html"])
	for _, glyph := range []string{"◐", "☰"} {
		if strings.Contains(layout, glyph) {
			t.Errorf("layout uses the text glyph %s", glyph)
		}
	}
	for _, attr := range []string{"data-theme-toggle", "data-sidebar-toggle"} {
		i := strings.Index(layout, attr)
		if i < 0 || !strings.Contains(layout[i:i+400], "<svg") {
			t.Errorf("%s button has no SVG icon", attr)
		}
	}
}

// Oat hides the menu button on wide screens with display: none; the docs
// stylesheet must not set display on it (v0.2.0 did, showing an empty box).
func TestStyleLeavesMenuButtonDisplayToOat(t *testing.T) {
	th, err := themeFS("")
	if err != nil {
		t.Fatal(err)
	}
	css := regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(string(th["style.css"]), "")
	if regexp.MustCompile(`(?m)^\s*button\s*\{[^}]*display`).MatchString(css) {
		t.Errorf("a bare button rule sets display, overriding Oat's menu-button visibility")
	}
	if regexp.MustCompile(`data-sidebar-toggle[^{]*\{[^}]*display`).MatchString(css) {
		t.Errorf("style.css sets display on the menu button")
	}
}
