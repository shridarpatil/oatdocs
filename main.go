// Command oatdocs builds a static documentation site, styled with Oat, from a
// folder of Markdown files.
//
//	oatdocs build [dir|site.json]          write the site to the out dir
//	oatdocs serve [dir|site.json] [addr]   build, serve (default localhost:4321), rebuild on change
//
// The dir (default ".") holds content/ and an optional site.json.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	path := "."
	if len(os.Args) > 2 {
		path = os.Args[2]
	}

	var err error
	switch os.Args[1] {
	case "build":
		var s *Site
		if s, err = Load(path); err == nil {
			err = s.Build()
		}
	case "serve":
		addr := defaultAddr
		if len(os.Args) > 3 {
			addr = os.Args[3]
		}
		err = Serve(path, addr)
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "oatdocs:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: oatdocs build|serve [dir|site.json] [addr]")
	os.Exit(2)
}
