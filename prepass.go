package main

import (
	"fmt"
	"html"
	"regexp"
	"strings"
)

// preprocess rewrites the docs dialect into CommonMark + raw HTML before
// goldmark sees it: `:::kind[Title]` callouts and the Starlight-style
// components tring's docs already use (Aside, CardGrid, Card, LinkCard,
// Steps, Tabs, TabItem), mapped to Oat markup. Keeping Starlight's names lets
// existing docs move over unchanged.
//
// It is line-based: a tag is only recognised when it is alone on its line
// (anything else passes through untouched), and nothing inside code fences is
// touched. Every emitted HTML line is fenced by blank lines so goldmark treats
// it as its own HTML block and parses the Markdown around it. Anything still
// open at the end of the file is closed so it can't swallow the page.
func preprocess(src string, mdx bool) string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	p := &prepass{}
	for _, line := range strings.Split(src, "\n") {
		p.line(line, mdx)
	}
	for len(p.open) > 0 {
		p.close(p.open[len(p.open)-1].kind)
	}
	return strings.Join(p.out, "\n")
}

type prepass struct {
	out       []string
	fenceChar byte // '`' or '~' while inside a fence
	fenceLen  int
	open      []block
}

// block is an open callout or component awaiting its closing line.
type block struct {
	kind   string // "callout", "cards", "card", "steps", "tabs", "tabitem"
	slot   int    // tabs: index in out reserved for the tablist
	labels []string
}

var (
	asideRe   = regexp.MustCompile(`^<Aside(\s[^>]*)?>$`)
	cardRe    = regexp.MustCompile(`^<Card(\s[^>]*)?>$`)
	tabItemRe = regexp.MustCompile(`^<TabItem(\s[^>]*)?>$`)
	linkRe    = regexp.MustCompile(`^<LinkCard\s[^>]*/>$`)
	attrRe    = regexp.MustCompile(`(\w+)="([^"]*)"`)
)

func (p *prepass) line(line string, mdx bool) {
	trim := strings.TrimSpace(line)

	if p.fenceChar != 0 {
		// CommonMark: the fence closes only on a run of the same character at
		// least as long as the opener, with nothing else on the line.
		if n := fenceRun(trim, p.fenceChar); n >= p.fenceLen && n == len(trim) {
			p.fenceChar = 0
		}
		p.out = append(p.out, line)
		return
	}
	for _, c := range []byte{'`', '~'} {
		if n := fenceRun(trim, c); n >= 3 {
			p.fenceChar, p.fenceLen = c, n
			p.out = append(p.out, line)
			return
		}
	}

	switch {
	case mdx && strings.HasPrefix(trim, "import "):
		// MDX imports of Starlight components; the components are built in.

	case trim == ":::" || trim == "</Aside>":
		p.close("callout")
	case strings.HasPrefix(trim, ":::") && !strings.ContainsAny(trim[3:4], " :"):
		kind, title := trim[3:], ""
		if i := strings.IndexByte(kind, '['); i >= 0 && strings.HasSuffix(kind, "]") {
			kind, title = kind[:i], kind[i+1:len(kind)-1]
		}
		p.callout(kind, title)
	case asideRe.MatchString(trim):
		a := attrs(trim)
		kind := a["type"]
		if kind == "" {
			kind = "note"
		}
		p.callout(kind, a["title"])

	case trim == "<CardGrid>":
		p.push(block{kind: "cards"}, `<div class="cards">`)
	case trim == "</CardGrid>":
		p.close("cards")
	case cardRe.MatchString(trim):
		p.push(block{kind: "card"}, fmt.Sprintf(`<article class="card"><h4>%s</h4>`, html.EscapeString(attrs(trim)["title"])))
	case trim == "</Card>":
		p.close("card")
	case linkRe.MatchString(trim):
		a := attrs(trim)
		// The wrapper <div> makes this a block-level HTML line; a bare <a>
		// would be inline HTML and end up inside a <p>.
		p.emit(fmt.Sprintf(`<div class="linkcard-wrap"><a class="card linkcard" href="%s"><strong>%s</strong><span>%s</span></a></div>`,
			html.EscapeString(a["href"]), html.EscapeString(a["title"]), html.EscapeString(a["description"])))
	case trim == "<Steps>":
		p.push(block{kind: "steps"}, `<div class="steps">`)
	case trim == "</Steps>":
		p.close("steps")

	case trim == "<Tabs>":
		// The tablist needs every label, so reserve its line and fill it on close.
		p.open = append(p.open, block{kind: "tabs", slot: len(p.out)})
		p.out = append(p.out, "")
	case tabItemRe.MatchString(trim):
		for i := len(p.open) - 1; i >= 0; i-- {
			if p.open[i].kind == "tabs" {
				p.open[i].labels = append(p.open[i].labels, attrs(trim)["label"])
				break
			}
		}
		p.push(block{kind: "tabitem"}, `<div role="tabpanel">`)
	case trim == "</TabItem>":
		p.close("tabitem")
	case trim == "</Tabs>":
		p.close("tabs")

	default:
		// Card bodies are prose; drop their indentation so a 4-space indent
		// inside <Card> isn't read as a code block.
		if n := len(p.open); n > 0 && p.open[n-1].kind == "card" {
			line = trim
		}
		p.out = append(p.out, line)
	}
}

// fenceRun is the number of leading c characters in s.
func fenceRun(s string, c byte) int {
	n := 0
	for n < len(s) && s[n] == c {
		n++
	}
	return n
}

// emit writes one HTML line as its own block.
func (p *prepass) emit(html string) {
	p.out = append(p.out, "", html, "")
}

func (p *prepass) push(b block, html string) {
	p.open = append(p.open, b)
	p.emit(html)
}

// close pops the innermost open block of kind (and anything opened inside it
// and left unclosed). A stray closing line with nothing open is dropped.
func (p *prepass) close(kind string) {
	i := len(p.open) - 1
	for i >= 0 && p.open[i].kind != kind {
		i--
	}
	if i < 0 {
		return
	}
	for len(p.open) > i {
		b := p.open[len(p.open)-1]
		p.open = p.open[:len(p.open)-1]
		switch b.kind {
		case "card":
			p.emit("</article>")
		case "tabs":
			var s strings.Builder
			// <ot-tabs> alone on its line, after a blank one, so goldmark
			// starts an HTML block rather than inline HTML inside a <p>.
			s.WriteString("\n<ot-tabs>\n" + `<div role="tablist">`)
			for _, l := range b.labels {
				fmt.Fprintf(&s, `<button role="tab">%s</button>`, html.EscapeString(l))
			}
			s.WriteString("</div>\n")
			p.out[b.slot] = s.String()
			p.emit("</ot-tabs>")
		default:
			p.emit("</div>")
		}
	}
}

// calloutVariant maps callout kinds to Oat alert variants; "note" has none.
var calloutVariant = map[string]string{"tip": "success", "caution": "warning", "danger": "danger"}

func (p *prepass) callout(kind, title string) {
	if title == "" {
		title = humanize(kind)
	}
	attr := ""
	if v := calloutVariant[kind]; v != "" {
		attr = fmt.Sprintf(` data-variant="%s"`, v)
	}
	// The title stays Markdown (it may hold `code`), as its own paragraph.
	p.push(block{kind: "callout"}, fmt.Sprintf(`<div role="alert" class="callout callout-%s"%s>`, html.EscapeString(kind), attr))
	p.out = append(p.out, "**"+title+"**", "")
}

func attrs(tag string) map[string]string {
	m := map[string]string{}
	for _, s := range attrRe.FindAllStringSubmatch(tag, -1) {
		m[s[1]] = s[2]
	}
	return m
}
