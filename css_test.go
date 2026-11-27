package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// cssFixture is a docs dir plus an app dir holding stylesheets the docs link
// via site.json "css", the way a project reuses its console theme.
func cssFixture(t *testing.T, css string, files map[string]string) (string, *Site) {
	t.Helper()
	root := t.TempDir()
	all := map[string]string{
		"docs/content/index.md": "# Home",
		"docs/site.json":        `{"base":"/p","css":` + css + `}`,
	}
	for k, v := range files {
		all[k] = v
	}
	writeFiles(t, root, all)
	s, err := Load(filepath.Join(root, "docs"))
	if err != nil {
		t.Fatal(err)
	}
	return root, s
}

func TestLoadConfigCSSPathsRelative(t *testing.T) {
	root, s := cssFixture(t, `["../app/theme.css"]`, nil)
	if len(s.CSS) != 1 || s.CSS[0] != filepath.Join(root, "app", "theme.css") {
		t.Errorf("CSS = %v", s.CSS)
	}
}

func TestBuildExtraCSS(t *testing.T) {
	_, s := cssFixture(t, `["../app/fonts.css","../app/theme.css"]`, map[string]string{
		"app/fonts.css": `@font-face { src: url('./fonts/plex/a.woff2') format('woff2'); }
@font-face { src: url("fonts/plex/b.woff2?v=1#x"); }
.x { background: url(data:image/png;base64,AAAA); }
.y { background: url(https://example.com/i.png); }
.z { background: url(/abs.png); }`,
		"app/fonts/plex/a.woff2": "A",
		"app/fonts/plex/b.woff2": "B",
		"app/theme.css":          ":root { --primary: green; }",
	})
	if err := s.Build(); err != nil {
		t.Fatal(err)
	}
	for f, want := range map[string]string{
		"_oatdocs/css/1/fonts.css":          "",
		"_oatdocs/css/1/fonts/plex/a.woff2": "A",
		"_oatdocs/css/1/fonts/plex/b.woff2": "B",
		"_oatdocs/css/2/theme.css":          ":root { --primary: green; }",
	} {
		got := readOut(t, s, f)
		if want != "" && got != want {
			t.Errorf("%s = %q, want %q", f, got, want)
		}
	}
	page := readOut(t, s, "index.html")
	custom := strings.Index(page, `href="/p/_oatdocs/custom.css"`)
	fonts := strings.Index(page, `href="/p/_oatdocs/css/1/fonts.css"`)
	theme := strings.Index(page, `href="/p/_oatdocs/css/2/theme.css"`)
	if custom < 0 || fonts < custom || theme < fonts {
		t.Errorf("stylesheets missing or out of order: custom %d fonts %d theme %d", custom, fonts, theme)
	}
}

func TestBuildExtraCSSMissingFile(t *testing.T) {
	root, s := cssFixture(t, `["../app/nope.css"]`, nil)
	if err := s.Build(); err == nil || !strings.Contains(err.Error(), filepath.Join(root, "app", "nope.css")) {
		t.Fatalf("err = %v, want one naming the css file", err)
	}
}

func TestBuildExtraCSSMissingAsset(t *testing.T) {
	_, s := cssFixture(t, `["../app/fonts.css"]`, map[string]string{
		"app/fonts.css": `@font-face { src: url('./fonts/gone.woff2'); }`,
	})
	if err := s.Build(); err == nil || !strings.Contains(err.Error(), "gone.woff2") {
		t.Fatalf("err = %v, want one naming the missing asset", err)
	}
}

func TestBuildExtraCSSAssetOutsideFolder(t *testing.T) {
	_, s := cssFixture(t, `["../app/css/fonts.css"]`, map[string]string{
		"app/css/fonts.css": `@font-face { src: url('../fonts/a.woff2'); }`,
		"app/fonts/a.woff2": "A",
	})
	if err := s.Build(); err == nil || !strings.Contains(err.Error(), "../fonts/a.woff2") {
		t.Fatalf("err = %v, want one naming the escaping url", err)
	}
	if _, err := os.Stat(s.Out); err == nil {
		t.Errorf("site written despite error")
	}
}
