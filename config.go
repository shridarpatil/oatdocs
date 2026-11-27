package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Config is a project's site.json. Every field is optional; paths are
// relative to the config's directory and made absolute by loadConfig.
type Config struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Base        string  `json:"base"` // URL prefix: "" for a root site, else "/x" with no trailing slash
	Repo        string  `json:"repo"`
	Content     string  `json:"content"`
	Public      string  `json:"public"`
	Out         string  `json:"out"`
	Theme       string  `json:"theme"`
	Sidebar     []Group `json:"sidebar"`
}

// Group is one sidebar section.
type Group struct {
	Label     string `json:"label"`
	Collapsed bool   `json:"collapsed"`
	Items     []Item `json:"items"`
}

// Item is one sidebar link to a page slug ("index" is the home page).
type Item struct {
	Label string `json:"label"`
	Slug  string `json:"slug"`
}

// loadConfig reads a site.json, or a docs dir whose site.json is optional.
func loadConfig(path string) (*Config, error) {
	dir := filepath.Dir(path)
	if fi, err := os.Stat(path); err == nil && fi.IsDir() {
		dir, path = path, filepath.Join(path, "site.json")
	}

	c := &Config{Content: "content", Public: "public", Out: "dist"}
	b, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := json.Unmarshal(b, c); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	case !os.IsNotExist(err):
		return nil, err
	}

	if c.Title == "" {
		c.Title = defaultTitle(dir)
	}
	abs := func(p string) string {
		if p == "" || filepath.IsAbs(p) {
			return p
		}
		return filepath.Join(dir, p)
	}
	c.Content, c.Public, c.Out, c.Theme = abs(c.Content), abs(c.Public), abs(c.Out), abs(c.Theme)

	c.Base = "/" + strings.Trim(c.Base, "/")
	if c.Base == "/" {
		c.Base = ""
	}
	return c, nil
}

// defaultTitle names the site after the project: the docs dir's parent when
// the dir is called "docs" (the usual layout), else the dir itself.
func defaultTitle(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		abs = dir
	}
	if filepath.Base(abs) == "docs" {
		abs = filepath.Dir(abs)
	}
	return humanize(filepath.Base(abs))
}

// humanize turns a file or folder name into a label: "api-reference" →
// "Api reference".
func humanize(name string) string {
	name = strings.NewReplacer("-", " ", "_", " ").Replace(name)
	if name == "" {
		return ""
	}
	return strings.ToUpper(name[:1]) + name[1:]
}
