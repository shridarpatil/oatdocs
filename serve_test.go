package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func serveFixture(t *testing.T) string {
	t.Helper()
	out := t.TempDir()
	writeFiles(t, out, map[string]string{
		"index.html":             "home",
		"guide/start/index.html": "start page",
		"404.html":               "not found page",
	})
	return out
}

func TestHandlerRedirects(t *testing.T) {
	h := newHandler("/tring", serveFixture(t))
	for _, p := range []string{"/", "/tring", "/other/"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", p, nil))
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/tring/" {
			t.Errorf("GET %s → %d %q, want 302 /tring/", p, rec.Code, rec.Header().Get("Location"))
		}
	}
}

func TestHandlerServes(t *testing.T) {
	out := serveFixture(t)
	for base, path := range map[string]string{"/tring": "/tring/guide/start/", "": "/guide/start/"} {
		rec := httptest.NewRecorder()
		newHandler(base, out).ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "start page") {
			t.Errorf("base %q GET %s → %d %q", base, path, rec.Code, rec.Body.String())
		}
	}
}

func TestHandler404(t *testing.T) {
	rec := httptest.NewRecorder()
	newHandler("/tring", serveFixture(t)).ServeHTTP(rec, httptest.NewRequest("GET", "/tring/nope/", nil))
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "not found page") {
		t.Errorf("→ %d %q, want 404 with 404.html", rec.Code, rec.Body.String())
	}
}

func TestFingerprintChanges(t *testing.T) {
	dir := t.TempDir()
	content, out := filepath.Join(dir, "content"), filepath.Join(dir, "dist")
	writeFiles(t, dir, map[string]string{"content/a.md": "a", "dist/index.html": "x"})

	before := fingerprint(content, filepath.Join(dir, "missing"))
	writeFiles(t, dir, map[string]string{"dist/new.html": "y"})
	if fingerprint(content, filepath.Join(dir, "missing")) != before {
		t.Errorf("fingerprint changed after writing to unwatched %s", out)
	}

	later := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(filepath.Join(content, "a.md"), later, later); err != nil {
		t.Fatal(err)
	}
	if fingerprint(content) == before {
		t.Errorf("fingerprint unchanged after touching a content file")
	}
}
