package main

import (
	"regexp"
	"strings"
)

// extractTokens keeps only what a docs site needs from an app's theme
// stylesheet: custom properties (and color-scheme) set on the page root
// (:root / html, with attribute or :not() qualifiers such as
// html[data-theme="dark"]), inside @media/@supports as written, plus
// @font-face rules. Everything else (component styles, the app's layout,
// element rules like html { font-size }) is dropped, and @layer wrappers are
// flattened so the tokens override Oat's own defaults.
//
// It is a small CSS reader, not a full parser: it understands comments,
// strings, parentheses (so `url(data:…;…)` is safe), nested rules with `&`,
// and at-rule blocks, which covers hand-written Oat themes.
func extractTokens(css string) string {
	var b strings.Builder
	emitTokens(&b, parseCSS(css), "", nil)
	return b.String()
}

// cssNode is a declaration, a rule, or an at-rule.
type cssNode struct {
	prelude string // selector, at-rule head ("@media …"), or "prop: value"
	body    []cssNode
	block   bool // has a {…} body
	raw     string
}

var rootSelRe = regexp.MustCompile(`^(?::root|html)(?:\[[^\]]*\]|:not\([^)]*\))*$`)

func emitTokens(b *strings.Builder, nodes []cssNode, parent string, wrap []string) {
	for _, n := range nodes {
		if !n.block {
			continue
		}
		head := strings.TrimSpace(n.prelude)
		if strings.HasPrefix(head, "@") {
			name := strings.ToLower(strings.Fields(head + " ")[0])
			switch name {
			case "@font-face":
				writeWrapped(b, wrap, n.raw)
			case "@layer":
				emitTokens(b, n.body, parent, wrap)
			case "@media", "@supports":
				emitTokens(b, n.body, parent, append(wrap[:len(wrap):len(wrap)], head))
			}
			continue
		}

		sel := resolveSelector(head, parent)
		if isRootSelector(sel) {
			var decls []string
			for _, d := range n.body {
				if d.block {
					continue
				}
				prop, _, _ := strings.Cut(d.prelude, ":")
				prop = strings.TrimSpace(prop)
				if strings.HasPrefix(prop, "--") || prop == "color-scheme" {
					decls = append(decls, "  "+strings.TrimSpace(d.prelude)+";")
				}
			}
			if len(decls) > 0 {
				writeWrapped(b, wrap, sel+" {\n"+strings.Join(decls, "\n")+"\n}")
			}
		}
		emitTokens(b, n.body, sel, wrap)
	}
}

func writeWrapped(b *strings.Builder, wrap []string, rule string) {
	for _, w := range wrap {
		b.WriteString(w + " {\n")
	}
	b.WriteString(rule + "\n")
	for range wrap {
		b.WriteString("}\n")
	}
}

// resolveSelector applies CSS nesting: `&` stands for the parent, and a
// nested selector without `&` is a descendant of it.
func resolveSelector(sel, parent string) string {
	if parent == "" {
		return sel
	}
	parts := splitTop(sel, ',')
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if strings.Contains(p, "&") {
			parts[i] = strings.ReplaceAll(p, "&", parent)
		} else {
			parts[i] = parent + " " + p
		}
	}
	return strings.Join(parts, ", ")
}

func isRootSelector(sel string) bool {
	for _, p := range splitTop(sel, ',') {
		if !rootSelRe.MatchString(strings.TrimSpace(p)) {
			return false
		}
	}
	return sel != ""
}

// splitTop splits s on sep outside brackets, parentheses and strings.
func splitTop(s string, sep byte) []string {
	var out []string
	depth, start := 0, 0
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == '\\' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '(' || c == '[':
			depth++
		case c == ')' || c == ']':
			depth--
		case c == sep && depth == 0:
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

// parseCSS reads a list of nodes until the end of input.
func parseCSS(s string) []cssNode {
	p := &cssReader{s: s}
	return p.block()
}

type cssReader struct {
	s string
	i int
}

// block reads nodes until a closing brace (consumed) or the end of input.
func (p *cssReader) block() []cssNode {
	var nodes []cssNode
	for {
		start := p.i
		head, end := p.until()
		switch end {
		case '{':
			body := p.block()
			nodes = append(nodes, cssNode{prelude: head, body: body, block: true, raw: strings.TrimSpace(p.s[start:p.i])})
		case ';':
			if h := strings.TrimSpace(head); h != "" {
				nodes = append(nodes, cssNode{prelude: h})
			}
		case '}', 0:
			if h := strings.TrimSpace(head); h != "" {
				nodes = append(nodes, cssNode{prelude: h})
			}
			return nodes
		}
	}
}

// until reads up to the next top-level '{', ';' or '}', skipping comments
// and honouring strings and parentheses. It returns the text read (comments
// removed) and the delimiter (0 at end of input), consuming the delimiter.
func (p *cssReader) until() (string, byte) {
	var b strings.Builder
	depth := 0
	for p.i < len(p.s) {
		c := p.s[p.i]
		switch {
		case c == '/' && p.i+1 < len(p.s) && p.s[p.i+1] == '*':
			end := strings.Index(p.s[p.i+2:], "*/")
			if end < 0 {
				p.i = len(p.s)
				return b.String(), 0
			}
			p.i += end + 4
			continue
		case c == '"' || c == '\'':
			j := p.i + 1
			for j < len(p.s) && p.s[j] != c {
				if p.s[j] == '\\' {
					j++
				}
				j++
			}
			if j >= len(p.s) {
				j = len(p.s) - 1
			}
			b.WriteString(p.s[p.i : j+1])
			p.i = j + 1
			continue
		case c == '(':
			depth++
		case c == ')':
			depth--
		case depth == 0 && (c == '{' || c == ';' || c == '}'):
			p.i++
			return b.String(), c
		}
		b.WriteByte(c)
		p.i++
	}
	return b.String(), 0
}
