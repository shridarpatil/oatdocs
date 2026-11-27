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
// existing docs move over unchanged. It is line-based: tags must sit on their
// own lines, and nothing inside code fences is touched. Anything still open
// at the end of the file is closed so it can't swallow the page.
func preprocess(src string, mdx bool) string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	p := &prepass{}
	for _, line := range strings.Split(src, "\n") {
		p.line(line, mdx)
	}
	for len(p.open) > 0 {
		p.close(p.open[len(p.open)-1].kind, "")
	}
	return strings.Join(p.out, "\n")
}

type prepass struct {
	out   []string
	fence string
	open  []block
}

// block is an open callout or component awaiting its closing line.
type block struct {
	kind   string // "callout", "cards", "card", "steps", "tabs", "tabitem"
	slot   int    // tabs: index in out reserved for the tablist
	labels []string
}

func (p *prepass) line(line string, mdx bool) {
	trim := strings.TrimSpace(line)
	ind := line[:len(line)-len(strings.TrimLeft(line, " \t"))]

	if p.fence != "" {
		if strings.HasPrefix(trim, p.fence) {
			p.fence = ""
		}
		p.out = append(p.out, line)
		return
	}
	if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
		p.fence = trim[:3]
		p.out = append(p.out, line)
		return
	}

	switch {
	case mdx && strings.HasPrefix(trim, "import "):
		// MDX imports of Starlight components; the components are built in.

	case trim == ":::" || trim == "</Aside>":
		p.close("callout", ind)
	case strings.HasPrefix(trim, ":::"):
		kind, title := trim[3:], ""
		if i := strings.IndexByte(kind, '['); i >= 0 && strings.HasSuffix(kind, "]") {
			kind, title = kind[:i], kind[i+1:len(kind)-1]
		}
		p.callout(kind, title)
	case strings.HasPrefix(trim, "<Aside"):
		a := attrs(trim)
		kind := a["type"]
		if kind == "" {
			kind = "note"
		}
		p.callout(kind, a["title"])

	case trim == "<CardGrid>":
		p.push(block{kind: "cards"}, ind+`<div class="cards">`)
	case trim == "</CardGrid>":
		p.close("cards", ind)
	case strings.HasPrefix(trim, "<Card ") || trim == "<Card>":
		p.push(block{kind: "card"}, ind+fmt.Sprintf(`<article class="card"><h4>%s</h4>`, html.EscapeString(attrs(trim)["title"])))
	case trim == "</Card>":
		p.close("card", ind)
	case strings.HasPrefix(trim, "<LinkCard"):
		a := attrs(trim)
		p.out = append(p.out, ind+fmt.Sprintf(`<a class="card linkcard" href="%s"><strong>%s</strong><span>%s</span></a>`,
			html.EscapeString(a["href"]), html.EscapeString(a["title"]), html.EscapeString(a["description"])))
	case trim == "<Steps>":
		p.push(block{kind: "steps"}, ind+`<div class="steps">`)
	case trim == "</Steps>":
		p.close("steps", ind)

	case trim == "<Tabs>":
		// The tablist needs every label, so reserve its line and fill it on close.
		p.push(block{kind: "tabs", slot: len(p.out)}, "")
	case strings.HasPrefix(trim, "<TabItem"):
		for i := len(p.open) - 1; i >= 0; i-- {
			if p.open[i].kind == "tabs" {
				p.open[i].labels = append(p.open[i].labels, attrs(trim)["label"])
				break
			}
		}
		p.push(block{kind: "tabitem"}, ind+`<div role="tabpanel">`)
	case trim == "</TabItem>":
		p.close("tabitem", ind)
	case trim == "</Tabs>":
		p.close("tabs", ind)

	default:
		p.out = append(p.out, line)
	}
}

func (p *prepass) push(b block, line string) {
	p.open = append(p.open, b)
	p.out = append(p.out, line)
}

// close pops the innermost open block of kind (and anything opened inside it
// and left unclosed). A stray closing line with nothing open is dropped.
func (p *prepass) close(kind, ind string) {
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
		case "callout":
			p.out = append(p.out, "", "</div>", "")
		case "card":
			p.out = append(p.out, ind+"</article>")
		case "tabs":
			var s strings.Builder
			// <ot-tabs> alone on its line, so goldmark starts an HTML block
			// rather than inline HTML inside a <p>.
			s.WriteString("<ot-tabs>\n" + `<div role="tablist">`)
			for _, l := range b.labels {
				fmt.Fprintf(&s, `<button role="tab">%s</button>`, html.EscapeString(l))
			}
			s.WriteString(`</div>`)
			p.out[b.slot] = s.String()
			p.out = append(p.out, ind+"</ot-tabs>")
		default:
			p.out = append(p.out, ind+"</div>")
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
	// The title stays Markdown (it may hold `code`), as its own paragraph; the
	// blank lines let the body parse as Markdown inside the raw <div>.
	p.push(block{kind: "callout"}, "")
	p.out = append(p.out, fmt.Sprintf(`<div role="alert" class="callout callout-%s"%s>`, html.EscapeString(kind), attr), "",
		"**"+title+"**", "")
}

var attrRe = regexp.MustCompile(`(\w+)="([^"]*)"`)

func attrs(tag string) map[string]string {
	m := map[string]string{}
	for _, s := range attrRe.FindAllStringSubmatch(tag, -1) {
		m[s[1]] = s[2]
	}
	return m
}
