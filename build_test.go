package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// buildFixture copies testdata/basic into a temp dir (so tests can change it)
// and builds it.
func buildFixture(t *testing.T) (*Site, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/basic")); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Build(); err != nil {
		t.Fatal(err)
	}
	return s, dir
}

func readOut(t *testing.T, s *Site, p string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(s.Out, p))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestBuildBasic(t *testing.T) {
	s, _ := buildFixture(t)
	for _, f := range []string{"index.html", "guide/start/index.html", "404.html", ".nojekyll", "favicon.svg",
		"_oatdocs/oat.min.css", "_oatdocs/oat.min.js", "_oatdocs/style.css", "_oatdocs/site.js",
		"_oatdocs/chroma.css", "_oatdocs/search.json"} {
		if _, err := os.Stat(filepath.Join(s.Out, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	if got := readOut(t, s, "_oatdocs/custom.css"); got != ":root { --primary: teal; }\n" {
		t.Errorf("custom.css = %q, want the project's", got)
	}
	if _, err := os.Stat(filepath.Join(s.Out, "_oatdocs/layout.html")); err == nil {
		t.Errorf("layout.html published")
	}
}

func TestBuildLinksUseBase(t *testing.T) {
	s, _ := buildFixture(t)
	page := readOut(t, s, "guide/start/index.html")
	for _, want := range []string{`href="/proj/_oatdocs/style.css"`, `href="/proj/"`, `href="/proj/favicon.svg"`} {
		if !strings.Contains(page, want) {
			t.Errorf("guide page missing %s", want)
		}
	}
	if !strings.Contains(page, "Previous") {
		t.Errorf("no prev link to Home")
	}
}

func TestBuildSearchIndex(t *testing.T) {
	s, _ := buildFixture(t)
	var idx []struct {
		T string   `json:"t"`
		U string   `json:"u"`
		H []string `json:"h"`
		X string   `json:"x"`
	}
	if err := json.Unmarshal([]byte(readOut(t, s, "_oatdocs/search.json")), &idx); err != nil {
		t.Fatal(err)
	}
	for _, e := range idx {
		if e.U == "/proj/guide/start/" {
			if e.T != "Getting started" || len(e.H) != 2 || e.H[1] != "Webhook signature" || !strings.Contains(e.X, "HMAC header") {
				t.Errorf("entry = %+v", e)
			}
			return
		}
	}
	t.Errorf("no entry for /proj/guide/start/ in %+v", idx)
}

func TestBuildNoJS(t *testing.T) {
	s, _ := buildFixture(t)
	page := readOut(t, s, "guide/start/index.html")
	for _, want := range []string{`href="/proj/guide/start/"`, `class="chroma"`, `role="alert"`, "Previous", `<summary>Guide</summary>`} {
		if !strings.Contains(page, want) {
			t.Errorf("static HTML missing %s", want)
		}
	}
}

func TestBuild404(t *testing.T) {
	s, _ := buildFixture(t)
	page := readOut(t, s, "404.html")
	if !strings.Contains(page, "Not found") || !strings.Contains(page, `href="/proj/"`) {
		t.Errorf("404 page:\n%s", page)
	}
}

func TestBuildFailureKeepsOldSite(t *testing.T) {
	s, dir := buildFixture(t)
	writeFiles(t, dir, map[string]string{"content/bad.md": "---\norder: x\n---\n"})
	s2, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s2.Build(); err == nil {
		t.Fatal("build with bad order succeeded")
	}
	if _, err := os.Stat(filepath.Join(s.Out, "index.html")); err != nil {
		t.Errorf("previous build removed: %v", err)
	}
}

func TestBuildExplicitSidebarUnknownSlug(t *testing.T) {
	_, dir := buildFixture(t)
	writeFiles(t, dir, map[string]string{"site.json": `{"sidebar":[{"label":"G","items":[{"label":"X","slug":"gone"}]}]}`})
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Build(); err == nil || !strings.Contains(err.Error(), "gone") {
		t.Fatalf("err = %v, want one naming the slug", err)
	}
}

func TestLoadMissingContent(t *testing.T) {
	dir := t.TempDir()
	s, err := Load(dir)
	if err == nil {
		err = s.Build()
	}
	if err == nil || !strings.Contains(err.Error(), filepath.Join(dir, "content")) {
		t.Fatalf("err = %v, want one naming the content folder", err)
	}
}
