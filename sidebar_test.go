package main

import (
	"reflect"
	"strings"
	"testing"
)

func sidebarFixture(t *testing.T) (string, map[string]*Page) {
	t.Helper()
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"index.md":           "---\ntitle: Home\n---\n",
		"about.md":           "---\ntitle: About\norder: 2\n---\n",
		"z.md":               "---\ntitle: Zed\norder: 1\n---\n",
		"api/b.md":           "---\ntitle: B\n---\n",
		"api/a.md":           "---\ntitle: A\n---\n",
		"guides/x.md":        "---\ntitle: X\nlabel: Ex\n---\n",
		"guides/_group.json": `{"label":"How-to","order":1,"collapsed":true}`,
		"deep/x/y.md":        "---\ntitle: Y\n---\n",
	})
	pages, err := loadPages(newMarkdown(), dir, "")
	if err != nil {
		t.Fatal(err)
	}
	return dir, pages
}

func TestAutoSidebar(t *testing.T) {
	dir, pages := sidebarFixture(t)
	got := autoSidebar(dir, pages)
	want := []Group{
		{Label: "", Items: []Item{{"Home", "index"}, {"Zed", "z"}, {"About", "about"}}},
		{Label: "How-to", Collapsed: true, Items: []Item{{"Ex", "guides/x"}}},
		{Label: "Api", Items: []Item{{"A", "api/a"}, {"B", "api/b"}}},
		{Label: "Deep", Items: []Item{{"Y", "deep/x/y"}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("autoSidebar =\n%+v\nwant\n%+v", got, want)
	}
}

func TestCheckSidebarUnknownSlug(t *testing.T) {
	_, pages := sidebarFixture(t)
	err := checkSidebar([]Group{{Label: "G", Items: []Item{{"Gone", "nope/missing"}}}}, pages)
	if err == nil || !strings.Contains(err.Error(), "nope/missing") {
		t.Fatalf("err = %v, want one naming the slug", err)
	}
	if err := checkSidebar([]Group{{Items: []Item{{"Home", "index"}}}}, pages); err != nil {
		t.Fatal(err)
	}
}

func TestBuildNavOpensCollapsedGroupOfCurrent(t *testing.T) {
	dir, pages := sidebarFixture(t)
	groups := autoSidebar(dir, pages)

	nav := buildNav(groups, "/b", pages["index"])
	if nav[1].Open {
		t.Errorf("collapsed group open while not current")
	}
	if !nav[2].Open || nav[2].Items[0].URL != "/b/api/a/" {
		t.Errorf("api group = %+v", nav[2])
	}
	if !nav[0].Items[0].Current {
		t.Errorf("index not marked current")
	}

	nav = buildNav(groups, "/b", pages["guides/x"])
	if !nav[1].Open || !nav[1].Items[0].Current {
		t.Errorf("collapsed group with current page not open: %+v", nav[1])
	}
}

func TestReadingOrder(t *testing.T) {
	dir, pages := sidebarFixture(t)
	var got []string
	for _, p := range readingOrder(autoSidebar(dir, pages), pages) {
		got = append(got, p.Slug)
	}
	want := []string{"index", "z", "about", "guides/x", "api/a", "api/b", "deep/x/y"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("readingOrder = %v, want %v", got, want)
	}
}
