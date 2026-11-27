package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// C1/I4: an out dir overlapping the sources must be refused before anything
// is deleted.
func TestOutOverlapRefused(t *testing.T) {
	for _, out := range []string{".", "..", "content", "content/site", "public", "theme/x"} {
		dir := filepath.Join(t.TempDir(), "docs")
		writeFiles(t, dir, map[string]string{
			"site.json":        `{"out":"` + out + `","theme":"theme"}`,
			"content/index.md": "hi",
			"public/a.txt":     "a",
			"theme/custom.css": "x",
			"notes.txt":        "keep",
		})
		s, err := Load(dir)
		if err == nil {
			err = s.Build()
		}
		if err == nil || !strings.Contains(err.Error(), "out") {
			t.Errorf("out %q: err = %v, want refusal", out, err)
		}
		for _, f := range []string{"site.json", "content/index.md", "notes.txt"} {
			if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
				t.Errorf("out %q deleted %s", out, f)
			}
		}
	}
}

// C2: fences close only on a run of the same character at least as long.
func TestPreprocessNestedFence(t *testing.T) {
	src := "````md\n```go\n:::note\nx\n:::\n```\n````\n:::tip\ny\n:::"
	out := preprocess(src, false)
	if !strings.HasPrefix(out, "````md\n```go\n:::note\nx\n:::\n```\n````\n") {
		t.Errorf("nested fence content changed:\n%s", out)
	}
	if !strings.Contains(out, "callout-tip") {
		t.Errorf("callout after the fence not processed:\n%s", out)
	}
}

// I1: Markdown right after a component tag must still be Markdown.
func TestComponentBodiesAreMarkdown(t *testing.T) {
	cases := map[string]string{
		"card":    "<CardGrid>\n  <Card title=\"A\">\n    Some **bold** text\n  </Card>\n</CardGrid>\n",
		"steps":   "<Steps>\n1. one **b**\n2. two\n</Steps>\n",
		"tabitem": "<Tabs>\n<TabItem label=\"x\">\nhello **b**\n</TabItem>\n</Tabs>\n",
	}
	for name, src := range cases {
		r := render(t, src)
		if !strings.Contains(r.HTML, "<strong>") {
			t.Errorf("%s body not parsed as markdown:\n%s", name, r.HTML)
		}
	}
	if r := render(t, "<Steps>\n1. one\n2. two\n</Steps>\n"); !strings.Contains(r.HTML, "<ol>") {
		t.Errorf("steps list not rendered:\n%s", r.HTML)
	}
}

func TestComponentsAfterParagraph(t *testing.T) {
	r := render(t, "Intro text\n<Tabs>\n<TabItem label=\"A\">\n\nx\n\n</TabItem>\n</Tabs>\n")
	if strings.Contains(r.HTML, "<p>Intro text\n<ot-tabs") {
		t.Errorf("tabs pulled into paragraph:\n%s", r.HTML)
	}
	r = render(t, "<CardGrid>\n<LinkCard title=\"Q\" href=\"/q/\" />\n\n<LinkCard title=\"R\" href=\"/r/\" />\n</CardGrid>\n")
	if strings.Contains(r.HTML, "<p><a class=\"card linkcard\"") {
		t.Errorf("link card wrapped in <p>:\n%s", r.HTML)
	}
	r = render(t, "Intro\n<LinkCard title=\"Q\" href=\"/q/\" />\n")
	if strings.Contains(r.HTML, "<p>Intro\n<") {
		t.Errorf("link card pulled into paragraph:\n%s", r.HTML)
	}
}

// I2: a component written on one line is passed through, never left open.
func TestOneLineComponentPassedThrough(t *testing.T) {
	r := render(t, "<Aside type=\"tip\">Inline body text</Aside>\n\nafter\n")
	if !strings.Contains(r.HTML, "Inline body text") || strings.Contains(r.HTML, `role="alert"`) {
		t.Errorf("one-line aside mangled:\n%s", r.HTML)
	}
	r = render(t, "<Card title=\"x\">body</Card>\n\nafter\n")
	if strings.Contains(r.HTML, `<article class="card">`) && !strings.Contains(r.HTML, "body") {
		t.Errorf("one-line card lost its body:\n%s", r.HTML)
	}
}

// I3: a folder's index.md heads its own group.
func TestAutoSidebarFolderIndex(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"index.md":       "---\ntitle: Home\n---\n",
		"guide/index.md": "---\ntitle: Guide overview\n---\n",
		"guide/start.md": "---\ntitle: Start\n---\n",
	})
	pages, err := loadPages(newMarkdown(), dir, "")
	if err != nil {
		t.Fatal(err)
	}
	g := autoSidebar(dir, pages)
	if len(g) != 2 || len(g[0].Items) != 1 || g[1].Label != "Guide" || len(g[1].Items) != 2 || g[1].Items[0].Slug != "guide" {
		t.Errorf("sidebar = %+v", g)
	}
}

// Serve URL printing for any listen address.
func TestServeURL(t *testing.T) {
	cases := map[string]string{
		":4321":          "http://localhost:4321/b/",
		"localhost:4321": "http://localhost:4321/b/",
		"127.0.0.1:8000": "http://127.0.0.1:8000/b/",
	}
	for addr, want := range cases {
		if got := serveURL(addr, "/b"); got != want {
			t.Errorf("serveURL(%q) = %q, want %q", addr, got, want)
		}
	}
	if defaultAddr != "localhost:4321" {
		t.Errorf("defaultAddr = %q, want localhost only", defaultAddr)
	}
}
