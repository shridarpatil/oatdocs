package main

import (
	"bytes"
	"crypto/sha512"
	"embed"
	"encoding/base64"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

//go:embed themes/default
var defaultTheme embed.FS

//go:embed presets/*.css
var presetFiles embed.FS

// oatVersion is the Oat release vendored in themes/default; the CDN option
// loads the same release, so keep the two in step when upgrading Oat.
const oatVersion = "1.1.0"

// presetNames lists the built-in presets: Oat's own demo themes.
func presetNames() []string {
	ents, _ := presetFiles.ReadDir("presets")
	var names []string
	for _, e := range ents {
		names = append(names, strings.TrimSuffix(e.Name(), ".css"))
	}
	sort.Strings(names)
	return names
}

func presetCSS(name string) ([]byte, error) {
	b, err := presetFiles.ReadFile("presets/" + name + ".css")
	if err != nil {
		return nil, fmt.Errorf("preset %q not found; choose one of: %s", name, strings.Join(presetNames(), ", "))
	}
	return b, nil
}

// oatAsset is how the page loads one Oat file: a URL plus, from a CDN, the
// Subresource Integrity hash of oatdocs' own vendored copy, so the browser
// refuses a CDN file that differs from what oatdocs ships.
type oatAsset struct {
	URL, Integrity string
}

func oatAssets(cdn bool, assets string) (css, js oatAsset, err error) {
	if !cdn {
		return oatAsset{URL: assets + "/oat.min.css"}, oatAsset{URL: assets + "/oat.min.js"}, nil
	}
	sri := func(name string) (string, error) {
		b, err := defaultTheme.ReadFile("themes/default/" + name)
		if err != nil {
			return "", err
		}
		sum := sha512.Sum384(b)
		return "sha384-" + base64.StdEncoding.EncodeToString(sum[:]), nil
	}
	base := "https://cdn.jsdelivr.net/npm/@knadh/oat@" + oatVersion + "/"
	if css.Integrity, err = sri("oat.min.css"); err != nil {
		return
	}
	if js.Integrity, err = sri("oat.min.js"); err != nil {
		return
	}
	css.URL, js.URL = base+"oat.min.css", base+"oat.min.js"
	return
}

// pageData is what layout.html receives. It is the contract custom themes are
// written against: changing it is a breaking change (see README "Theming").
type pageData struct {
	Site       *Config
	Page       *Page
	Nav        []navGroup
	Prev, Next *Page
	Assets     string   // URL prefix of theme assets: base + "/_oatdocs"
	Home       string   // site root URL: base + "/"
	Favicon    string   // favicon URL, "" when the project has none
	CSS        []string // URLs of site.json "css" then "tokens" stylesheets, linked after custom.css
	Preset     string   // URL of the built-in preset stylesheet, "" when none
	OatCSS     oatAsset // Oat's stylesheet: bundled, or from the CDN with an integrity hash
	OatJS      oatAsset
}

// themeFiles is a theme as path → contents: the embedded default overlaid by
// a project's theme dir. It is an fs.FS for template parsing; directories
// aren't opened, so callers iterate the map to copy files.
type themeFiles map[string][]byte

// themeFS layers dir (if set) over the default theme: a same-named file
// replaces the default's, new files are added. A project only copies the
// files it wants to change.
func themeFS(dir string) (themeFiles, error) {
	m := themeFiles{}
	base, err := fs.Sub(defaultTheme, "themes/default")
	if err != nil {
		return nil, err
	}
	if err := m.add(base); err != nil {
		return nil, err
	}
	if dir != "" {
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			return nil, fmt.Errorf("theme folder %s not found", dir)
		}
		if err := m.add(os.DirFS(dir)); err != nil {
			return nil, err
		}
	}
	return m, nil
}

func (m themeFiles) add(src fs.FS) error {
	return fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(src, p)
		if err != nil {
			return err
		}
		m[p] = b
		return nil
	})
}

// writeTo copies every theme file except the layout into dir, and except
// Oat itself when it comes from the CDN.
func (m themeFiles) writeTo(dir string, skipOat bool) error {
	for p, b := range m {
		if p == "layout.html" || skipOat && (p == "oat.min.css" || p == "oat.min.js") {
			continue
		}
		if err := writeFile(filepath.Join(dir, filepath.FromSlash(p)), b); err != nil {
			return err
		}
	}
	return nil
}

// Open implements fs.FS for files only.
func (m themeFiles) Open(name string) (fs.File, error) {
	b, ok := m[name]
	if !ok {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return &memFile{name: name, Reader: bytes.NewReader(b), size: int64(len(b))}, nil
}

type memFile struct {
	*bytes.Reader
	name string
	size int64
}

func (f *memFile) Stat() (fs.FileInfo, error) { return f, nil }
func (f *memFile) Close() error               { return nil }
func (f *memFile) Name() string               { return path.Base(f.name) }
func (f *memFile) Size() int64                { return f.size }
func (f *memFile) Mode() fs.FileMode          { return 0o444 }
func (f *memFile) ModTime() time.Time         { return time.Time{} }
func (f *memFile) IsDir() bool                { return false }
func (f *memFile) Sys() any                   { return nil }

func writeFile(p string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o644)
}
