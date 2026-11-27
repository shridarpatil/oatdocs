---
title: Project layout
description: Where pages, images and settings go, and how files map to URLs.
order: 2
---

A docs folder looks like this. Only `content/` is required.

```
docs/
  site.json                    # optional settings
  content/                     # pages (required)
    index.md
    guides/
      _group.json              # optional: sidebar group label, order, collapsed
      deploy.md
  public/                      # copied as-is: favicon.svg, images
  theme/                       # optional: files that replace parts of the theme
  dist/                        # build output (add it to .gitignore)
```

## Pages and URLs

Every `.md` file under `content/` is a page. `.mdx` files work too; see
[Writing pages](/oatdocs/guides/writing-pages/). Each page is published as a folder with an
`index.html`, so URLs end in a slash and work on any static host.

| File | URL |
|---|---|
| `content/index.md` | `/` |
| `content/guides/deploy.md` | `/guides/deploy/` |
| `content/sdk/index.md` | `/sdk/` |

With `"base": "/my-project"`, each URL starts with `/my-project` instead.

:::caution[Two files, one URL]
`guides.md` and `guides/index.md` would both become `/guides/`. oatdocs stops the build and
names both files rather than letting one silently replace the other.
:::

## Static files

Everything in `public/` is copied to the root of the site. Reference it with the base path:
`public/images/screenshot.png` is served at `/my-project/images/screenshot.png`.

If `public/favicon.svg` exists, every page links it as the site icon.

## Only `content/` becomes pages

oatdocs reads pages from the content folder and nothing else. Notes, plans or drafts kept
elsewhere in `docs/` never end up on the site. If the content folder is missing, the build
stops and tells you which path it looked for.
