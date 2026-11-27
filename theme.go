package main

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"time"
)

//go:embed themes/default
var defaultTheme embed.FS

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

// writeTo copies every theme file except the layout into dir.
func (m themeFiles) writeTo(dir string) error {
	for p, b := range m {
		if p == "layout.html" {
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
