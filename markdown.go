package main

import (
	"bytes"
	"fmt"
	"html"
	"regexp"
	"sort"
	"strings"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Heading is an h2/h3 for a page's "On this page" list.
type Heading struct {
	ID, Text string
	Level    int
}

// rendered is one page's Markdown turned into HTML, plus what the layout and
// search index need from it.
type rendered struct {
	HTML string
	TOC  []Heading
	Text string // plain text with entities decoded, for search
}

// newMarkdown is CommonMark + GFM with heading IDs and raw HTML (docs are
// author-written and trusted; the pre-pass emits raw HTML too). Code blocks go
// through codeRenderer rather than goldmark-highlighting: ~40 lines here
// instead of another module.
func newMarkdown() goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(
			gmhtml.WithUnsafe(),
			renderer.WithNodeRenderers(util.Prioritized(newCodeRenderer(), 100)),
		),
	)
}

// renderMarkdown runs the pre-pass, renders, and collects the TOC and text.
func renderMarkdown(md goldmark.Markdown, src string, mdx bool) (rendered, error) {
	source := []byte(preprocess(src, mdx))
	doc := md.Parser().Parse(text.NewReader(source))

	var r rendered
	err := ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		h, ok := n.(*ast.Heading)
		if !entering || !ok {
			return ast.WalkContinue, nil
		}
		if h.Level == 2 || h.Level == 3 {
			id, _ := h.AttributeString("id")
			idb, _ := id.([]byte)
			r.TOC = append(r.TOC, Heading{ID: string(idb), Text: nodeText(h, source), Level: h.Level})
		}
		return ast.WalkSkipChildren, nil
	})
	if err != nil {
		return r, err
	}

	var buf bytes.Buffer
	if err := md.Renderer().Render(&buf, source, doc); err != nil {
		return r, err
	}
	r.HTML = buf.String()
	r.Text = strings.Join(strings.Fields(html.UnescapeString(tagRe.ReplaceAllString(r.HTML, " "))), " ")
	return r, nil
}

var tagRe = regexp.MustCompile(`<[^>]*>`)

func nodeText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch t := c.(type) {
		case *ast.Text:
			b.Write(t.Segment.Value(src))
		case *ast.String:
			b.Write(t.Value)
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

// codeRenderer highlights fenced code at build time with chroma, using CSS
// classes so one stylesheet (chromaCSS) serves light and dark.
type codeRenderer struct {
	f     *chromahtml.Formatter
	style *chroma.Style
}

func newCodeRenderer() *codeRenderer {
	return &codeRenderer{f: chromahtml.New(chromahtml.WithClasses(true)), style: styles.Fallback} // class mode: the style only drives class names; colours come from chromaCSS
}

func (r *codeRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, r.render)
}

func (r *codeRenderer) render(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	node := n.(*ast.FencedCodeBlock)
	var code bytes.Buffer
	for i := 0; i < node.Lines().Len(); i++ {
		seg := node.Lines().At(i)
		code.Write(seg.Value(src))
	}

	// Unknown or missing languages fall back to plain text, still escaped.
	lexer := lexers.Get(string(node.Language(src)))
	if lexer == nil {
		lexer = lexers.Fallback
	}
	it, err := chroma.Coalesce(lexer).Tokenise(nil, code.String())
	if err != nil {
		return ast.WalkStop, err
	}
	return ast.WalkSkipChildren, r.f.Format(w, r.style, it)
}

// chromaCSS is the highlighting stylesheet. Instead of a fixed palette it
// maps chroma's token types onto Oat's theme variables, so code follows each
// project's brand (theme, preset or app tokens) in light and dark alike:
// keywords and tags --primary, strings --success, numbers and constants
// --warning, comments --muted-foreground, everything else --foreground.
func chromaCSS() (string, error) {
	var classes []string
	for tt, class := range chroma.StandardTypes {
		if class != "" && tokenStyle(tt) != "" {
			classes = append(classes, class)
		}
	}
	sort.Strings(classes)
	byClass := map[string]chroma.TokenType{}
	for tt, class := range chroma.StandardTypes {
		byClass[class] = tt
	}

	var b strings.Builder
	b.WriteString(".chroma { color: var(--foreground); }\n")
	for _, class := range classes {
		fmt.Fprintf(&b, ".chroma .%s { %s }\n", class, tokenStyle(byClass[class]))
	}
	// Text a lexer can't parse (an HTTP request line in a json block, a
	// placeholder like {id}) is an error token. In docs that is noise, so it
	// reads as plain text. Last, so nothing above overrides it.
	b.WriteString("\n.chroma .err { color: inherit; background-color: transparent; }\n")
	return b.String(), nil
}

// tokenStyle is the CSS for one token type, "" to leave it plain.
func tokenStyle(tt chroma.TokenType) string {
	color := func(v string) string { return "color: var(" + v + ");" }
	switch {
	case tt == chroma.Error:
		return ""
	case tt == chroma.GenericDeleted:
		return color("--danger")
	case tt == chroma.GenericInserted:
		return color("--success")
	case tt == chroma.GenericHeading || tt == chroma.GenericSubheading:
		return color("--primary") + " font-weight: 600;"
	case tt == chroma.GenericEmph:
		return "font-style: italic;"
	case tt == chroma.GenericStrong:
		return "font-weight: 600;"
	case tt.InCategory(chroma.Comment):
		return color("--muted-foreground") + " font-style: italic;"
	case tt == chroma.KeywordConstant, tt == chroma.NameConstant, tt == chroma.NameAttribute:
		return color("--warning")
	case tt.InCategory(chroma.Keyword), tt == chroma.NameTag, tt == chroma.NameBuiltin,
		tt == chroma.NameFunction, tt == chroma.NameClass:
		return color("--primary")
	case tt.InSubCategory(chroma.LiteralString):
		return color("--success")
	case tt.InSubCategory(chroma.LiteralNumber):
		return color("--warning")
	}
	return ""
}
