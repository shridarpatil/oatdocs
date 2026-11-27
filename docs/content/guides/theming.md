---
title: Theming
description: Use your app's colours and fonts, or change any part of the default theme.
order: 3
---

oatdocs' layout styles never hard-code a colour. They use [Oat](https://oat.ink)'s theme
variables, such as `--primary`, `--card`, `--secondary` and `--font-sans`. Set those variables
and the whole site follows: the sidebar, links, code, tables and the "On this page" highlight.

There are three ways to set them, from least to most effort.

## Use your app's theme

If your app is built with Oat, its stylesheet already sets those variables. Point `site.json`
at it:

```json
{
  "css": ["../frontend/src/assets/fonts.css"],
  "tokens": ["../frontend/src/assets/theme.css"]
}
```

The paths above are an example. Each entry is the path to a stylesheet, relative to the folder
holding `site.json`, so use wherever your app keeps its styles, under any name:

| App stylesheet | Entry in `docs/site.json` |
|---|---|
| `frontend/src/assets/theme.css` | `"../frontend/src/assets/theme.css"` |
| `web/src/oat-theme.css` | `"../web/src/oat-theme.css"` |
| `ui/styles/brand.css` | `"../ui/styles/brand.css"` |

If a path is wrong, the build stops and names the path it couldn't find.

- **`tokens`** reads an app stylesheet and keeps only what a theme is made of: the `--…`
  variables and `color-scheme` set on `:root` or `html` (including `html[data-theme="dark"]`
  and inside `@media`), plus `@font-face` rules. The app's own component and layout rules are
  left out, so your app's buttons, panels and `html { font-size }` don't leak into the docs.
- **`css`** links a stylesheet as-is. Use it for files that hold nothing app-specific, like a
  file of `@font-face` rules.

Fonts and images a stylesheet loads with relative `url(...)` paths are published with it. The
docs pick up any change to the app's theme the next time they build.

:::caution[Keep variables on the page root]
`tokens` reads variables from `:root` and `html` rules only. If an app sets them on another
selector, such as `.app { --primary: … }`, the docs fall back to Oat's defaults.
:::

:::tip[Rebuild on theme changes]
If CI only rebuilds the docs when `docs/**` changes, add the theme files to the workflow's
`paths` too. See [Deploying to GitHub Pages](/oatdocs/guides/github-pages/).
:::

## Override a few variables

To set colours just for the docs, create a theme folder with a `custom.css`, and name the
folder in `site.json` with `"theme": "theme"`:

```css
/* docs/theme/custom.css */
:root {
  --primary: light-dark(#0d9488, #14b8a6);
  --ring: light-dark(#0d9488, #14b8a6);
}
```

`light-dark()` gives the light value and the dark value in one place.

## Replace theme files

The default theme is built into oatdocs:

| File | What it does |
|---|---|
| `layout.html` | The page structure, as a Go `html/template`. |
| `style.css` | The docs layout: top bar, sidebar, page text, code, callouts. |
| `custom.css` | Empty; reserved for your variables. |
| `site.js` | Search, the dark mode toggle, and the "On this page" highlight. |
| `oat.min.css`, `oat.min.js` | Oat itself, at a pinned version. |

Any file in your theme folder with the same name replaces the built-in one. Files with new
names are added. You only copy the files you want to change. If you replace `layout.html`, see
[Template data](/oatdocs/reference/template-data/) for what it receives.

## Load order

Each page links its stylesheets in this order, so later ones win:

1. `oat.min.css`: Oat's defaults
2. `chroma.css`: code highlighting
3. `style.css`: the docs layout
4. `custom.css`: your theme folder's variables
5. each `css` file, then each `tokens` file, in the order listed in `site.json`

## Dark mode

The toggle in the top bar sets `data-theme="dark"` or `data-theme="light"` on `<html>` and
remembers the choice. Until someone picks one, the system setting decides. Themes can define
dark values either with `light-dark()` or under `html[data-theme="dark"]`; both work.
