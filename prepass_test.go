package main

import (
	"strings"
	"testing"
)

func TestPreprocess(t *testing.T) {
	tabs := "<Tabs>\n  <TabItem label=\"A\">\n\nx\n\n  </TabItem>\n  <TabItem label=\"B\">\n\ny\n\n  </TabItem>\n</Tabs>"
	cases := []struct {
		name   string
		src    string
		mdx    bool
		has    []string
		hasNot []string
	}{
		{name: "titled caution", src: ":::caution[Keep `x` private]\nText\n:::",
			has: []string{`data-variant="warning"`, "**Keep `x` private**", "</div>"}},
		{name: "note default title", src: ":::note\nN\n:::",
			has: []string{"callout-note", "**Note**"}, hasNot: []string{"data-variant"}},
		{name: "tip and danger variants", src: ":::tip\na\n:::\n:::danger\nb\n:::",
			has: []string{`data-variant="success"`, `data-variant="danger"`}},
		{name: "aside", src: "<Aside type=\"danger\" title=\"Careful\">\nx\n</Aside>",
			has: []string{`data-variant="danger"`, "**Careful**", "</div>"}},
		{name: "mdx import dropped", src: "import { Card } from 'x';\n\ntext", mdx: true,
			hasNot: []string{"import"}},
		{name: "md import kept", src: "import { Card } from 'x';\n", has: []string{"import { Card }"}},
		{name: "tabs", src: tabs,
			has: []string{"<ot-tabs>\n" + `<div role="tablist"><button role="tab">A</button><button role="tab">B</button></div>`, "</ot-tabs>"}},
		{name: "cards", src: "<CardGrid>\n  <Card title=\"Calls\" icon=\"phone\">\n    Text\n  </Card>\n</CardGrid>",
			has: []string{`<div class="cards">`, `<article class="card"><h4>Calls</h4>`, "</article>", "</div>"}},
		{name: "linkcard escaped", src: `<LinkCard title="a&b" description="d" href="/x/" />`,
			has: []string{`<div class="linkcard-wrap"><a class="card linkcard" href="/x/"><strong>a&amp;b</strong><span>d</span></a></div>`}},
		{name: "steps", src: "<Steps>\n\n1. one\n\n</Steps>", has: []string{`<div class="steps">`, "</div>"}},
		{name: "unclosed callout", src: ":::tip\nunclosed", has: []string{"</div>"}},
		{name: "crlf", src: ":::caution\r\nx\r\n:::\r\n", has: []string{`data-variant="warning"`, "</div>"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out := preprocess(c.src, c.mdx)
			for _, s := range c.has {
				if !strings.Contains(out, s) {
					t.Errorf("missing %q in:\n%s", s, out)
				}
			}
			for _, s := range c.hasNot {
				if strings.Contains(out, s) {
					t.Errorf("unexpected %q in:\n%s", s, out)
				}
			}
		})
	}
}

func TestPreprocessTabsBeforePanels(t *testing.T) {
	out := preprocess("<Tabs>\n<TabItem label=\"A\">\n\nx\n\n</TabItem>\n</Tabs>", false)
	if strings.Index(out, `role="tablist"`) > strings.Index(out, `role="tabpanel"`) {
		t.Errorf("tablist after panel:\n%s", out)
	}
}

func TestPreprocessUnclosedTabs(t *testing.T) {
	out := preprocess("<Tabs>\n<TabItem label=\"A\">\n\nx", false)
	if !strings.HasSuffix(strings.TrimSpace(out), "</ot-tabs>") || !strings.Contains(out, `<button role="tab">A</button>`) {
		t.Errorf("unclosed tabs not closed:\n%s", out)
	}
}

func TestPreprocessFenceUntouched(t *testing.T) {
	src := "```md\n:::danger\n<Card title=\"x\">\nimport x\n```\n~~~\n:::\n~~~"
	if out := preprocess(src, true); out != src {
		t.Errorf("fenced content changed:\n%s", out)
	}
}
