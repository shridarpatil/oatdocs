package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for p, body := range files {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLoadConfigDirWithoutSiteJSON(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "myproj", "docs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	c, err := loadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"Title":   "Myproj",
		"Content": filepath.Join(dir, "content"),
		"Public":  filepath.Join(dir, "public"),
		"Out":     filepath.Join(dir, "dist"),
		"Base":    "",
	}
	got := map[string]string{"Title": c.Title, "Content": c.Content, "Public": c.Public, "Out": c.Out, "Base": c.Base}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
	if c.Sidebar != nil {
		t.Errorf("Sidebar = %v, want nil", c.Sidebar)
	}
}

func TestLoadConfigFile(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"site.json": `{"title":"Tring","base":"/tring/","content":"src"}`})
	for _, path := range []string{dir, filepath.Join(dir, "site.json")} {
		c, err := loadConfig(path)
		if err != nil {
			t.Fatal(err)
		}
		if c.Title != "Tring" || c.Base != "/tring" || c.Content != filepath.Join(dir, "src") {
			t.Errorf("loadConfig(%s) = %+v", path, c)
		}
	}
}

func TestLoadConfigBase(t *testing.T) {
	for in, want := range map[string]string{"": "", "/": "", "tring": "/tring", "/a/b/": "/a/b"} {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{"site.json": `{"base":"` + in + `"}`})
		c, err := loadConfig(dir)
		if err != nil {
			t.Fatal(err)
		}
		if c.Base != want {
			t.Errorf("base %q → %q, want %q", in, c.Base, want)
		}
	}
}

func TestLoadConfigBadJSON(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"site.json": `{"title":`})
	_, err := loadConfig(dir)
	if err == nil || !strings.Contains(err.Error(), filepath.Join(dir, "site.json")) {
		t.Fatalf("err = %v, want one naming site.json", err)
	}
}

func TestHumanize(t *testing.T) {
	for in, want := range map[string]string{"api-reference": "Api reference", "sdk_js": "Sdk js", "": ""} {
		if got := humanize(in); got != want {
			t.Errorf("humanize(%q) = %q, want %q", in, got, want)
		}
	}
}
