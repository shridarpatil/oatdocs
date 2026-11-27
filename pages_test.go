package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPageURL(t *testing.T) {
	cases := []struct{ base, slug, want string }{
		{"", "index", "/"},
		{"", "a/b", "/a/b/"},
		{"/tring", "index", "/tring/"},
		{"/tring", "sdk", "/tring/sdk/"},
		{"/tring", "a/b", "/tring/a/b/"},
	}
	for _, c := range cases {
		if got := pageURL(c.base, c.slug); got != c.want {
			t.Errorf("pageURL(%q, %q) = %q, want %q", c.base, c.slug, got, c.want)
		}
	}
}

func TestLoadPagesSlugs(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"index.md":      "---\ntitle: Home\ndescription: The start\n---\nhi",
		"guides/sso.md": "---\ntitle: Single sign-on\nlabel: SSO\norder: 3\n---\nx",
		"sdk/index.md":  "# sdk",
		"quick.mdx":     "import x from 'y';\n\nq",
	})
	pages, err := loadPages(newMarkdown(), dir, "/b")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"index", "guides/sso", "sdk", "quick"} {
		if pages[s] == nil {
			t.Errorf("missing slug %q (have %v)", s, keys(pages))
		}
	}
	if p := pages["guides/sso"]; p.Title != "Single sign-on" || p.Label != "SSO" || p.Order != 3 || p.URL != "/b/guides/sso/" {
		t.Errorf("sso page = %+v", p)
	}
	if p := pages["index"]; p.Description != "The start" || p.URL != "/b/" {
		t.Errorf("index page = %+v", p)
	}
	if p := pages["sdk"]; p.Title != "Sdk" || p.URL != "/b/sdk/" {
		t.Errorf("sdk page = %+v", p)
	}
	if strings.Contains(string(pages["quick"].HTML), "import") {
		t.Errorf("mdx import not dropped")
	}
}

func TestLoadPagesDuplicateSlug(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"foo.md": "a", "foo/index.md": "b"})
	_, err := loadPages(newMarkdown(), dir, "")
	if err == nil || !strings.Contains(err.Error(), "foo.md") || !strings.Contains(err.Error(), filepath.Join("foo", "index.md")) {
		t.Fatalf("err = %v, want one naming both files", err)
	}
}

func TestLoadPagesMissingContent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "content")
	_, err := loadPages(newMarkdown(), dir, "")
	if err == nil || !strings.Contains(err.Error(), dir) {
		t.Fatalf("err = %v, want one naming %s", err, dir)
	}
}

func TestLoadPagesBadOrder(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"x.md": "---\norder: two\n---\n"})
	_, err := loadPages(newMarkdown(), dir, "")
	if err == nil || !strings.Contains(err.Error(), "x.md") {
		t.Fatalf("err = %v, want one naming x.md", err)
	}
}

func keys(m map[string]*Page) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
