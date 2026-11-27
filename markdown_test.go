package main

import (
	"strings"
	"testing"
)

func render(t *testing.T, src string) rendered {
	t.Helper()
	r, err := renderMarkdown(newMarkdown(), src, false)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestRenderHeadingsTOC(t *testing.T) {
	r := render(t, "## Placing calls\n\n### POST /v1/calls\n\n#### deep\n")
	if len(r.TOC) != 2 {
		t.Fatalf("TOC = %+v, want 2 entries", r.TOC)
	}
	want := []struct {
		text  string
		level int
	}{{"Placing calls", 2}, {"POST /v1/calls", 3}}
	for i, w := range want {
		h := r.TOC[i]
		if h.Text != w.text || h.Level != w.level || h.ID == "" {
			t.Errorf("TOC[%d] = %+v, want %q level %d", i, h, w.text, w.level)
		}
		if !strings.Contains(r.HTML, `id="`+h.ID+`"`) {
			t.Errorf("HTML has no id %q", h.ID)
		}
	}
}

func TestRenderCodeHighlighted(t *testing.T) {
	r := render(t, "```go\nfunc main() {}\n```\n")
	if !strings.Contains(r.HTML, `class="chroma"`) || !strings.Contains(r.HTML, `<span class=`) {
		t.Errorf("not highlighted:\n%s", r.HTML)
	}
}

func TestRenderCodeUnknownLang(t *testing.T) {
	for _, src := range []string{"```mermaid\na --> <b>\n```\n", "```\na --> <b>\n```\n"} {
		r := render(t, src)
		if !strings.Contains(r.HTML, "&lt;b&gt;") || !strings.Contains(r.HTML, "a --") {
			t.Errorf("code lost or unescaped for %q:\n%s", src, r.HTML)
		}
	}
}

func TestRenderTextForSearch(t *testing.T) {
	r := render(t, "Drop a `<script>` tag\n")
	if !strings.Contains(r.Text, "<script>") || strings.Contains(r.Text, "&lt;") {
		t.Errorf("Text = %q", r.Text)
	}
}

func TestRenderTable(t *testing.T) {
	if r := render(t, "| a | b |\n|---|---|\n| 1 | 2 |\n"); !strings.Contains(r.HTML, "<table>") {
		t.Errorf("no table:\n%s", r.HTML)
	}
}

func TestRenderCallout(t *testing.T) {
	r := render(t, ":::caution\nBe **careful**.\n:::\n")
	if !strings.Contains(r.HTML, `role="alert"`) || !strings.Contains(r.HTML, "<strong>careful</strong>") {
		t.Errorf("callout body not rendered as markdown:\n%s", r.HTML)
	}
}

// <ot-tabs> must start its own HTML block: if the tablist shares its line,
// goldmark treats the line as inline HTML in a <p>, and the browser closes
// the <p> around an empty <ot-tabs>, leaving Oat's tabs uninitialised.
func TestRenderTabsBlock(t *testing.T) {
	r := render(t, "<Tabs>\n  <TabItem label=\"A\">\n\nx\n\n  </TabItem>\n</Tabs>\n")
	if strings.Contains(r.HTML, "<p><ot-tabs") || !strings.Contains(r.HTML, "<ot-tabs>\n") {
		t.Errorf("ot-tabs not a block:\n%s", r.HTML)
	}
}

func TestChromaCSS(t *testing.T) {
	css, err := chromaCSS()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(css, ".chroma") || !strings.Contains(css, ":root[data-theme=dark]") {
		t.Errorf("chroma css missing light or dark rules")
	}
}

// Chroma marks text a lexer can't parse (e.g. an HTTP request line in a
// json block) as an error token, which the GitHub styles paint white on red.
// Docs mix such snippets routinely, so errors must render as plain text.
func TestChromaCSSNeutralErrors(t *testing.T) {
	css, err := chromaCSS()
	if err != nil {
		t.Fatal(err)
	}
	i := strings.LastIndex(css, ".chroma .err")
	if i < 0 || !strings.Contains(css[i:], "background-color: transparent") || !strings.Contains(css[i:], "color: inherit") {
		t.Errorf("no neutral .err override at the end of chroma.css")
	}
}
