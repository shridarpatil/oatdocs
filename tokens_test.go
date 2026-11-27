package main

import (
	"path/filepath"
	"strings"
	"testing"
)

const appTheme = `/* App theme { with braces; in a comment } */
@import "./other.css";
@layer theme-overrides {
  html { font-size: 14px; }
  :root {
    --primary: light-dark(#137a5a, #3ccf8e);
    --font-sans: "IBM Plex Sans", "A;B {x}", sans-serif;
    --bg: url(data:image/png;base64,AA;BB);
    color-scheme: light dark;
    &[data-theme=dark] { --primary: #3ccf8e; }
  }
  .card { --card-pad: 1rem; padding: 1rem; }
  [data-detail-page] .card h3 { font-size: 1rem; }
}
html[data-theme="dark"] { --primary: #0f0; color-scheme: dark; padding: 0; }
:root:not([data-theme="light"]), html { --ring: red; }
@media (prefers-color-scheme: dark) { :root { --c: 3; } .x { --d: 4; } }
@font-face { font-family: "Plex"; src: url('./fonts/a.woff2'); }
td { padding: 0.5rem; }
`

func TestExtractTokens(t *testing.T) {
	out := extractTokens(appTheme)
	for _, want := range []string{
		"--primary: light-dark(#137a5a, #3ccf8e)",
		`--font-sans: "IBM Plex Sans", "A;B {x}", sans-serif`,
		"--bg: url(data:image/png;base64,AA;BB)",
		"color-scheme: light dark",
		":root[data-theme=dark]",
		`html[data-theme="dark"]`,
		"--primary: #0f0",
		"color-scheme: dark",
		`:root:not([data-theme="light"]), html`,
		"--ring: red",
		"@media (prefers-color-scheme: dark)",
		"--c: 3",
		"@font-face",
		"url('./fonts/a.woff2')",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	for _, bad := range []string{"font-size", "14px", ".card", "--card-pad", "--d", "@layer", "@import", "padding", "td"} {
		if strings.Contains(out, bad) {
			t.Errorf("unexpected %q in:\n%s", bad, out)
		}
	}
}

func TestExtractTokensEmpty(t *testing.T) {
	if out := strings.TrimSpace(extractTokens(".a { color: red; }")); out != "" {
		t.Errorf("got %q, want nothing", out)
	}
}

func TestBuildTokens(t *testing.T) {
	_, s := cssFixture(t, `["../app/fonts.css"], "tokens": ["../app/theme.css"]`, map[string]string{
		"app/fonts.css":     ".f {}",
		"app/theme.css":     appTheme,
		"app/fonts/a.woff2": "A",
	})
	if err := s.Build(); err != nil {
		t.Fatal(err)
	}
	tok := readOut(t, s, "_oatdocs/tokens/1/theme.css")
	if !strings.Contains(tok, "--primary") || strings.Contains(tok, "font-size") {
		t.Errorf("tokens file = %s", tok)
	}
	if readOut(t, s, "_oatdocs/tokens/1/fonts/a.woff2") != "A" {
		t.Errorf("font not copied")
	}
	page := readOut(t, s, "index.html")
	css := strings.Index(page, `href="/p/_oatdocs/css/1/fonts.css"`)
	tokens := strings.Index(page, `href="/p/_oatdocs/tokens/1/theme.css"`)
	if css < 0 || tokens < css {
		t.Errorf("tokens stylesheet missing or before css: css %d tokens %d", css, tokens)
	}
}

func TestLoadConfigTokensRelative(t *testing.T) {
	root, s := cssFixture(t, `[], "tokens": ["../app/theme.css"]`, nil)
	if len(s.Tokens) != 1 || s.Tokens[0] != filepath.Join(root, "app", "theme.css") {
		t.Errorf("Tokens = %v", s.Tokens)
	}
}
