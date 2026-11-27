package main

import (
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Serve builds the site, serves it under its base path, and rebuilds when an
// input changes. It polls instead of using a file-watcher dependency; 500ms
// is quick enough for editing docs. A failed rebuild is logged and the last
// good build keeps serving (Build only swaps output in on success).
func Serve(cfgPath, addr string) error {
	s, err := Load(cfgPath)
	if err != nil {
		return err
	}
	if err := s.Build(); err != nil {
		return err
	}

	// Base and Out are fixed for this run (changing them needs a restart);
	// capture them before the watcher starts replacing s.
	h, url := newHandler(s.Base, s.Out), serveURL(addr, s.Base)

	// Watch the config file and the inputs, never Out: every build would
	// trigger the next.
	cfgFile := cfgPath
	if fi, err := os.Stat(cfgPath); err == nil && fi.IsDir() {
		cfgFile = filepath.Join(cfgPath, "site.json")
	}
	go func() {
		watched := func(s *Site) []string {
			w := []string{cfgFile, s.Content, s.Public, s.Theme}
			for _, f := range append(append([]string{}, s.CSS...), s.Tokens...) {
				w = append(w, filepath.Dir(f)) // the stylesheet and the fonts it loads
			}
			return w
		}
		last := fingerprint(watched(s)...)
		for range time.Tick(500 * time.Millisecond) {
			fp := fingerprint(watched(s)...)
			if fp == last {
				continue
			}
			last = fp
			ns, err := Load(cfgPath)
			if err == nil {
				err = ns.Build()
			}
			if err != nil {
				log.Println("rebuild failed:", err)
				continue
			}
			s = ns
			log.Println("rebuilt")
		}
	}()

	log.Println("serving", url)
	return http.ListenAndServe(addr, h)
}

// newHandler serves out under base, redirecting anything outside base to
// the site root and answering unknown paths with 404.html, as a static host
// like GitHub Pages would.
func newHandler(base, out string) http.Handler {
	files := http.FileServer(http.Dir(out))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, base+"/") {
			http.Redirect(w, r, base+"/", http.StatusFound)
			return
		}
		p := path.Clean("/" + strings.TrimPrefix(r.URL.Path, base))
		target := filepath.Join(out, filepath.FromSlash(p))
		if strings.HasSuffix(r.URL.Path, "/") {
			target = filepath.Join(target, "index.html")
		}
		if _, err := os.Stat(target); err != nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			if b, err := os.ReadFile(filepath.Join(out, "404.html")); err == nil {
				_, _ = w.Write(b)
			}
			return
		}
		r.URL.Path = strings.TrimPrefix(r.URL.Path, base)
		files.ServeHTTP(w, r)
	})
}

// fingerprint summarizes every file under paths (count, mtimes, sizes);
// missing paths are skipped.
func fingerprint(paths ...string) string {
	var n, sum int64
	for _, p := range paths {
		if p == "" {
			continue
		}
		_ = filepath.WalkDir(p, func(_ string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if info, err := d.Info(); err == nil {
				n++
				sum += info.ModTime().UnixNano() + info.Size()
			}
			return nil
		})
	}
	return fmt.Sprint(n, ":", sum)
}

// defaultAddr listens on loopback only: a docs preview may hold unpublished
// pages, so it shouldn't be reachable from the local network by default.
const defaultAddr = "localhost:4321"

// serveURL is the URL to print for a listen address.
func serveURL(addr, base string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "http://" + addr + base + "/"
	}
	if host == "" {
		host = "localhost"
	}
	return "http://" + net.JoinHostPort(host, port) + base + "/"
}
