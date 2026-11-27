package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func siteWith(t *testing.T, siteJSON string) *Site {
	t.Helper()
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"content/index.md": "# Home", "site.json": siteJSON})
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestPresetsAvailable(t *testing.T) {
	want := []string{"blue", "green", "orange", "rose", "slate", "stone"}
	if got := presetNames(); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("presetNames = %v, want %v", got, want)
	}
}

func TestBuildPreset(t *testing.T) {
	s := siteWith(t, `{"preset":"blue","base":"/p"}`)
	if err := s.Build(); err != nil {
		t.Fatal(err)
	}
	css := readOut(t, s, "_oatdocs/preset.css")
	if !strings.Contains(css, ":root") || !strings.Contains(css, "--primary") || strings.Contains(css, "data-demo-theme") {
		t.Errorf("preset.css = %s", css)
	}
	page := readOut(t, s, "index.html")
	p, c := strings.Index(page, `href="/p/_oatdocs/preset.css"`), strings.Index(page, `href="/p/_oatdocs/custom.css"`)
	if p < 0 || c < p {
		t.Errorf("preset.css missing or after custom.css: %d %d", p, c)
	}
}

func TestBuildNoPreset(t *testing.T) {
	s := siteWith(t, `{}`)
	if err := s.Build(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.Out, "_oatdocs", "preset.css")); err == nil {
		t.Errorf("preset.css published without a preset")
	}
	if strings.Contains(readOut(t, s, "index.html"), "preset.css") {
		t.Errorf("preset.css linked without a preset")
	}
}

func TestPresetUnknown(t *testing.T) {
	s := siteWith(t, `{"preset":"purple"}`)
	err := s.Build()
	if err == nil || !strings.Contains(err.Error(), "purple") || !strings.Contains(err.Error(), "slate") {
		t.Fatalf("err = %v, want one naming the preset and the valid ones", err)
	}
}

func TestBuildOatCDN(t *testing.T) {
	s := siteWith(t, `{"oat":"cdn"}`)
	if err := s.Build(); err != nil {
		t.Fatal(err)
	}
	page := readOut(t, s, "index.html")
	for _, want := range []string{
		`href="https://cdn.jsdelivr.net/npm/@knadh/oat@` + oatVersion + `/oat.min.css" integrity="sha384-`,
		`src="https://cdn.jsdelivr.net/npm/@knadh/oat@` + oatVersion + `/oat.min.js" integrity="sha384-`,
		`crossorigin="anonymous"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page missing %s", want)
		}
	}
	for _, f := range []string{"oat.min.css", "oat.min.js"} {
		if _, err := os.Stat(filepath.Join(s.Out, "_oatdocs", f)); err == nil {
			t.Errorf("%s published in cdn mode", f)
		}
	}
}

func TestBuildOatBundledDefault(t *testing.T) {
	s := siteWith(t, `{}`)
	if err := s.Build(); err != nil {
		t.Fatal(err)
	}
	page := readOut(t, s, "index.html")
	if !strings.Contains(page, `href="/_oatdocs/oat.min.css"`) || strings.Contains(page, "jsdelivr") {
		t.Errorf("default should link the bundled Oat")
	}
}

func TestOatBadValue(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"content/index.md": "# Home", "site.json": `{"oat":"web"}`})
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), `"web"`) {
		t.Fatalf("err = %v, want one naming the bad value", err)
	}
}
