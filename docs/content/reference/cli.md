---
title: Command line
description: The build and serve commands.
order: 2
---

```
oatdocs build [dir | site.json]
oatdocs serve [dir | site.json] [address]
```

Both commands take the docs folder, or the path of its `site.json`. The default is the
current folder.

Run oatdocs with `go run` so each project pins its own version:

```bash
go run github.com/shridarpatil/oatdocs@v0.1.2 build docs
```

Or install it once:

```bash
go install github.com/shridarpatil/oatdocs@v0.1.2
oatdocs serve docs
```

## build

Builds the site into the `out` folder (`docs/dist` by default). The build happens in a
temporary folder beside it, which replaces the old output only when every page has built, so
a failed build never leaves a half-written site behind.

## serve

Builds the site and serves it at http://localhost:4321/ (under `base`, if one is set). It then
checks for changes every half second and rebuilds when a page, image, theme file, `site.json`,
or a `css` / `tokens` stylesheet changes. Refresh the browser to see the result.

If a rebuild fails, the error is printed and the last good build keeps being served.

The server only listens on your own machine by default. To choose another address, pass it as
the third argument:

```bash
oatdocs serve docs 127.0.0.1:8000
```

:::caution
`serve` is for previewing. Don't expose it to a network; publish the output of `build`
instead.
:::
