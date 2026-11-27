---
title: Template data
description: What layout.html receives, for themes that replace it.
order: 3
---

`layout.html` is a Go [`html/template`](https://pkg.go.dev/html/template). It is executed once
for each page, and once more for `404.html`. Themes are written against these fields, so a
change to them is a breaking change and is noted in the release.

| Field | Contents |
|---|---|
| `.Site` | The `site.json` settings: `.Title`, `.Description`, `.Base`, `.Repo`, … |
| `.Page.Title` | The page title. |
| `.Page.Description` | The description, or empty. |
| `.Page.URL` | The page's URL, including the base path. |
| `.Page.Slug` | The path under `content/` without the extension, such as `guides/deploy`. |
| `.Page.HTML` | The rendered page body. |
| `.Page.TOC` | The h2 and h3 headings, each with `.ID`, `.Text` and `.Level`. |
| `.Nav` | The sidebar groups, each with `.Label` (empty for the first group of root pages), `.Open` and `.Items`. Each item has `.Label`, `.URL` and `.Current`. |
| `.Prev`, `.Next` | The neighbouring pages in sidebar order, or nil. |
| `.Assets` | The URL of the theme's files: `<base>/_oatdocs`. |
| `.Home` | The site's root URL: `<base>/`. |
| `.Favicon` | `<base>/favicon.svg` when `public/favicon.svg` exists, otherwise empty. |
| `.CSS` | The URLs of the `css` and `tokens` stylesheets, in the order they should be linked. |
| `.Preset` | The URL of the preset stylesheet, or empty. |
| `.OatCSS`, `.OatJS` | Oat's files, each with `.URL` and `.Integrity` (set only when loading from the CDN). |

## A minimal layout

```html
<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>{{.Page.Title}} | {{.Site.Title}}</title>
  <link rel="stylesheet" href="{{.OatCSS.URL}}"{{with .OatCSS.Integrity}} integrity="{{.}}" crossorigin="anonymous"{{end}}>
  <link rel="stylesheet" href="{{.Assets}}/chroma.css">
  {{with .Preset}}<link rel="stylesheet" href="{{.}}">{{end}}
  <link rel="stylesheet" href="{{.Assets}}/custom.css">
  {{range .CSS}}<link rel="stylesheet" href="{{.}}">{{end}}
</head>
<body>
  <nav>{{range .Nav}}{{range .Items}}<a href="{{.URL}}">{{.Label}}</a> {{end}}{{end}}</nav>
  <main><h1>{{.Page.Title}}</h1>{{.Page.HTML}}</main>
</body>
</html>
```

The search index is published at `{{.Assets}}/search.json` as a list of
`{"t": title, "u": url, "h": [headings], "x": text}`, for themes that bring their own search.
