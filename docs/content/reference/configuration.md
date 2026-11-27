---
title: Configuration
description: Every site.json setting.
order: 1
---

`docs/site.json` is optional. Every setting has a default, and paths are relative to the
folder holding `site.json`.

```json
{
  "title": "My project",
  "description": "What it does, in one line.",
  "base": "/my-project",
  "repo": "https://github.com/me/my-project",
  "content": "content",
  "public": "public",
  "out": "dist",
  "theme": "theme",
  "preset": "blue",
  "oat": "bundled",
  "css": ["../web/src/fonts.css"],
  "tokens": ["../web/src/theme.css"],
  "sidebar": []
}
```

| Setting | Default | What it does |
|---|---|---|
| `title` | project folder name | The site name in the top bar and browser tabs. When the docs folder is called `docs`, the default is its parent folder's name. |
| `description` | | The meta description for pages that have none. |
| `base` | `""` | The URL path the site lives under, such as `/my-project`. Leave it out for a site at the root of a domain. |
| `repo` | | Adds a GitHub link to the top bar. |
| `content` | `content` | The folder of pages. |
| `public` | `public` | Files copied as-is to the root of the site. |
| `out` | `dist` | Where the built site goes. |
| `theme` | | A folder of files that replace parts of the built-in theme. See [Theming](/oatdocs/guides/theming/). |
| `preset` | | A built-in colour preset: `slate`, `stone`, `rose`, `blue`, `green` or `orange`. See [Theming](/oatdocs/guides/theming/#pick-a-preset). |
| `oat` | `bundled` | `bundled` publishes Oat with the site; `cdn` loads it from jsDelivr with integrity hashes. |
| `css` | | Stylesheets linked as-is, after the theme. |
| `tokens` | | App stylesheets to take only theme variables and `@font-face` rules from. |
| `sidebar` | generated | A hand-written sidebar. See [Sidebar](/oatdocs/guides/sidebar/). |

## Safety checks

The build stops with an error, before anything is written, when:

- the content folder doesn't exist
- `out` is the docs folder itself, contains it, or overlaps `content`, `public` or `theme`.
  The build replaces `out` completely, so this protects your source files.
- a `sidebar` item names a page that doesn't exist
- two files map to the same URL
- a page's `order` isn't a whole number
- a `css` or `tokens` file, or a font it loads, is missing
- `preset` names a preset that doesn't exist, or `oat` is not `bundled` or `cdn`
- a file in `public/` has the same path as a generated page

A failed build leaves the previous output in place.
