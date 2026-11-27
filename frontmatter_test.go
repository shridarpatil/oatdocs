package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestFrontMatter(t *testing.T) {
	src := "---\ntitle: \"Hi\"\norder: 2\n---\nbody"
	for _, s := range []string{src, strings.ReplaceAll(src, "\n", "\r\n")} {
		meta, body := frontMatter(s)
		if want := map[string]string{"title": "Hi", "order": "2"}; !reflect.DeepEqual(meta, want) {
			t.Errorf("meta = %v, want %v", meta, want)
		}
		if body != "body" {
			t.Errorf("body = %q, want %q", body, "body")
		}
	}

	meta, body := frontMatter("# No front matter\n")
	if len(meta) != 0 || body != "# No front matter\n" {
		t.Errorf("got %v %q", meta, body)
	}
}
