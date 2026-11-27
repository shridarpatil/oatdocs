package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// groupMeta is an optional _group.json in a top-level content folder.
type groupMeta struct {
	Label     string `json:"label"`
	Order     *int   `json:"order"`
	Collapsed bool   `json:"collapsed"`
}

// unordered sorts after any explicit order, so adding `order` to one item
// never pushes it behind everything that has none.
const unordered = int(^uint(0) >> 1)

// autoSidebar generates the sidebar when site.json has none. Root-level pages
// form an unlabelled first group (index first); each top-level folder is a
// group, with deeper folders folded into it. Pages sort by `order` then
// title; folders by their _group.json order, then name. Items without an
// order come after those with one.
func autoSidebar(contentDir string, pages map[string]*Page) []Group {
	type group struct {
		Group
		key   string
		order int
		pages []*Page
	}
	groups := map[string]*group{}
	for _, p := range pages {
		// Group by file path, not slug: guide/index.md has slug "guide" but
		// belongs to the guide group.
		key, _, nested := strings.Cut(filepath.ToSlash(p.Src), "/")
		if !nested {
			key = ""
		}
		g := groups[key]
		if g == nil {
			g = &group{key: key, order: unordered, Group: Group{Label: humanize(key)}}
			if key != "" {
				var m groupMeta
				if b, err := os.ReadFile(filepath.Join(contentDir, key, "_group.json")); err == nil && json.Unmarshal(b, &m) == nil {
					if m.Label != "" {
						g.Label = m.Label
					}
					if m.Order != nil {
						g.order = *m.Order
					}
					g.Collapsed = m.Collapsed
				}
			}
			groups[key] = g
		}
		g.pages = append(g.pages, p)
	}

	list := make([]*group, 0, len(groups))
	for _, g := range groups {
		sort.Slice(g.pages, func(i, j int) bool {
			a, b := g.pages[i], g.pages[j]
			// The group's landing page (root index, or the folder's index) first.
			if ai, bi := a.Slug == "index" || a.Slug == g.key, b.Slug == "index" || b.Slug == g.key; ai != bi {
				return ai
			}
			if oa, ob := pageOrder(a), pageOrder(b); oa != ob {
				return oa < ob
			}
			return a.Title < b.Title
		})
		for _, p := range g.pages {
			g.Items = append(g.Items, Item{Label: p.navLabel(), Slug: p.Slug})
		}
		list = append(list, g)
	}
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if (a.key == "") != (b.key == "") {
			return a.key == ""
		}
		if a.order != b.order {
			return a.order < b.order
		}
		return a.key < b.key
	})

	out := make([]Group, len(list))
	for i, g := range list {
		out[i] = g.Group
	}
	return out
}

// checkSidebar rejects an explicit sidebar that links to a missing page,
// rather than publishing a dead link.
func checkSidebar(groups []Group, pages map[string]*Page) error {
	for _, g := range groups {
		for _, it := range g.Items {
			if pages[it.Slug] == nil {
				return fmt.Errorf("sidebar %q: no page for slug %q", g.Label, it.Slug)
			}
		}
	}
	return nil
}

type navItem struct {
	Label, URL string
	Current    bool
}

type navGroup struct {
	Label string
	Open  bool
	Items []navItem
}

// buildNav is the sidebar as seen from one page: a collapsed group opens when
// it holds the current page.
func buildNav(groups []Group, base string, current *Page) []navGroup {
	out := make([]navGroup, 0, len(groups))
	for _, g := range groups {
		ng := navGroup{Label: g.Label, Open: !g.Collapsed}
		for _, it := range g.Items {
			ni := navItem{Label: it.Label, URL: pageURL(base, it.Slug), Current: current != nil && it.Slug == current.Slug}
			if ni.Current {
				ng.Open = true
			}
			ng.Items = append(ng.Items, ni)
		}
		out = append(out, ng)
	}
	return out
}

// readingOrder is the sidebar flattened, for prev/next links.
func readingOrder(groups []Group, pages map[string]*Page) []*Page {
	var out []*Page
	for _, g := range groups {
		for _, it := range g.Items {
			if p := pages[it.Slug]; p != nil {
				out = append(out, p)
			}
		}
	}
	return out
}

func pageOrder(p *Page) int {
	if !p.hasOrder {
		return unordered
	}
	return p.Order
}
