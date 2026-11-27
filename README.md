# oatdocs

**Documentation:** https://shridarpatil.github.io/oatdocs/ (built with oatdocs).

A small static documentation generator for Go projects. It turns a folder of Markdown into a
docs site styled with [Oat](https://oat.ink): sidebar, "On this page", code highlighting,
light/dark mode, search, prev/next links. The output is plain static files for GitHub Pages or
any static host.

It exists to replace npm-based docs toolchains (Astro/Starlight pulls in ~290 packages) with
something small enough to read end to end.

## Dependencies

The binary uses two Go modules, plus one that chroma needs:

| Module | Why |
|---|---|
| `github.com/yuin/goldmark` | Markdown (CommonMark + GFM). Has no dependencies of its own. |
| `github.com/alecthomas/chroma/v2` | Code highlighting at build time. |
| `github.com/dlclark/regexp2/v2` | Regex engine used by chroma's lexers. |

`go list -m all` also shows `alecthomas/assert`, `alecthomas/repr` and `hexops/gotextdiff`.
Only chroma's own tests use them, and none of them is compiled into oatdocs. Oat 1.1.0
(`oat.min.css`, `oat.min.js`) is copied into `themes/default/` and embedded in the binary.
There is no npm anywhere.

## Usage

```bash
go run github.com/shridarpatil/oatdocs@v0.1.0 build docs     # writes docs/dist
go run github.com/shridarpatil/oatdocs@v0.1.0 serve docs     # http://localhost:4321, rebuilds on change
```

Both commands take a docs folder or a path to its `site.json`; the default is `.`. `serve` takes
an optional address as its third argument (default `:4321`). It rebuilds whenever an input
changes, and you refresh the browser yourself. If a rebuild fails, it keeps serving the last good
build and logs the error.

## Project layout

```
docs/
  site.json                    # optional
  content/**/*.md              # pages (.mdx accepted too); this folder is required
  content/<folder>/_group.json # optional, one per sidebar group
  public/                      # copied as-is to the site root (favicon.svg, images)
  theme/                       # optional theme overrides (name it in site.json)
```

Each page is published at a directory URL: `content/index.md` becomes `/`, `content/guides/sso.md`
becomes `/guides/sso/`, and `content/sdk/index.md` becomes `/sdk/`.

### site.json

Every key is optional. Paths are relative to `site.json`.

| Key | Default | |
|---|---|---|
| `title` | project folder name | The parent folder's name when the docs folder is called `docs`. |
| `description` | | Meta description for pages that have none of their own. |
| `base` | `""` | URL prefix, for example `"/myproject"` for `user.github.io/myproject`. |
| `repo` | | Adds a GitHub link to the top bar. |
| `content` | `content` | |
| `public` | `public` | |
| `out` | `dist` | |
| `theme` | | Folder of theme overrides. |
| `preset` | | Built-in colour preset (Oat's demo themes): `slate`, `stone`, `rose`, `blue`, `green`, `orange`. |
| `oat` | `bundled` | `cdn` loads Oat from jsDelivr with integrity hashes instead of publishing it. |
| `tokens` | | App stylesheets to take only the theme from: custom properties (`--…`) and `color-scheme` set on `:root`/`html` (incl. `html[data-theme="dark"]`, inside `@media`), plus `@font-face`. The app's component and layout rules are dropped. Linked after `css`. |
| `css` | | Extra stylesheets, linked after the theme in this order: `["../web/src/fonts.css", "../web/src/theme.css"]`. Each is copied with the local files it loads via `url(...)` (fonts, images), so a project can use its app's theme as-is. A missing file fails the build. |
| `sidebar` | generated | `[{"label", "collapsed", "items": [{"label", "slug"}]}]`. The build fails if a slug has no page. |

### Front matter

Front matter is a block of flat `key: value` lines. It is not YAML.

```markdown
---
title: Quickstart
description: Run it in five minutes.
label: Start here   # sidebar text, defaults to title
order: 2            # sidebar position
---
```

### Generated sidebar

When `site.json` has no `sidebar`, oatdocs builds one from the folders:

- Pages at the content root form the first group, which has no label. `index` comes first.
- Each top-level folder becomes a group. Deeper folders fold into their top-level group.
- Within a group, pages sort by `order`, then by title. Groups sort by the `order` in their
  `_group.json`, then by name. Anything without an `order` comes after everything that has one.
- `_group.json` takes the form `{"label": "API Reference", "order": 3, "collapsed": true}`. A
  collapsed group still opens on its own pages.

## Markdown

oatdocs supports CommonMark and GFM (tables, task lists, strikethrough, autolinks). Headings get
`id`s, and raw HTML is allowed. It adds a few extras, using Starlight's syntax so existing docs
move over unchanged:

```markdown
:::note
Plain note.
:::

:::caution[Custom title]
`tip`, `caution` and `danger` are coloured; `note` is neutral.
:::

<Steps>

1. First
2. Second

</Steps>

<Tabs>
  <TabItem label="Docker">

Content in Markdown.

  </TabItem>
</Tabs>

<CardGrid>
  <Card title="Fast">Text</Card>
  <LinkCard title="Quickstart" description="Start here" href="/getting-started/" />
</CardGrid>
```

Put each tag and each `:::` line on its own line. `<Aside type="caution" title="…">` works the
same as `:::caution`. In `.mdx` files, `import` lines are dropped, and no other MDX features are
supported. A block left open at the end of a file is closed automatically.

## Theming

The default theme is embedded in the binary. Its files are `layout.html`, `style.css`,
`custom.css` (empty), `site.js`, `oat.min.css` and `oat.min.js`. A project's theme folder
replaces any of these files by name and can add new ones. To change colours, the theme only
needs a `custom.css`:

```css
:root { --primary: light-dark(#0d9488, #14b8a6); --ring: light-dark(#0d9488, #14b8a6); }
```

Every theme file except `layout.html` is published under `<base>/_oatdocs/`.

To reuse an app's own Oat theme without copying it, point `site.json` at its stylesheets:

```json
{ "css": ["../frontend/src/assets/fonts.css"], "tokens": ["../frontend/src/assets/theme.css"] }
```

`tokens` keeps only the theme variables and `@font-face` rules, so the app's own component and
layout CSS (and things like `html { font-size }`) don't leak into the docs; `css` links a file
as-is. Both load after `custom.css`, so their values win, and files they load with relative
`url(...)` paths (fonts) are published alongside.

`layout.html` is a Go `html/template`. It receives the data below. Themes depend on this
contract, so changing it is a breaking change.

| Field | Type |
|---|---|
| `.Site` | the `site.json` values (`Title`, `Description`, `Base`, `Repo`, ...) |
| `.Page` | `Title`, `Description`, `URL`, `Slug`, `HTML`, `TOC` (`[]{ID, Text, Level}`; h2 and h3 only) |
| `.Nav` | `[]{Label, Open, Items []{Label, URL, Current}}`; the first group may have no label |
| `.Prev`, `.Next` | the neighbouring pages, or nil |
| `.Assets` | `<base>/_oatdocs` |
| `.Home` | `<base>/` |
| `.Favicon` | `<base>/favicon.svg` when `public/favicon.svg` exists, otherwise `""` |
| `.CSS` | URLs of the `site.json` `css` then `tokens` stylesheets, in order |
| `.Preset` | URL of the preset stylesheet, or `""` |
| `.OatCSS`, `.OatJS` | Oat's files: `.URL`, and `.Integrity` when loaded from the CDN |

Content, the sidebar, code highlighting and prev/next links are static HTML. Search, tabs, the
theme toggle and the mobile menu need JavaScript.

## GitHub Pages

```yaml
- uses: actions/setup-go@v5
  with: { go-version: stable }
- run: go run github.com/shridarpatil/oatdocs@v0.1.0 build docs
- uses: actions/upload-pages-artifact@v3
  with: { path: docs/dist }
- uses: actions/deploy-pages@v4
```

The build writes `.nojekyll` and `404.html`.

## Not included

Landing pages, blogs, versioned docs, translations, plugins, image processing, link checking,
live reload. oatdocs is meant to stay small.

## License

Apache-2.0.
