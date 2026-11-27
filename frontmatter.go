package main

import "strings"

// frontMatter splits a leading `---` block of flat `key: value` lines from
// the body. Flat lines only, so no YAML library is needed. Line endings are
// normalized to \n first so files saved on Windows parse the same.
func frontMatter(src string) (map[string]string, string) {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	meta := map[string]string{}
	if !strings.HasPrefix(src, "---\n") {
		return meta, src
	}
	end := strings.Index(src[4:], "\n---")
	if end < 0 {
		return meta, src
	}
	for _, l := range strings.Split(src[4:4+end], "\n") {
		k, v, ok := strings.Cut(l, ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		}
		meta[strings.TrimSpace(k)] = v
	}
	body := src[4+end+len("\n---"):]
	// Drop the rest of the closing --- line.
	if i := strings.IndexByte(body, '\n'); i >= 0 {
		body = body[i+1:]
	} else {
		body = ""
	}
	return meta, body
}
