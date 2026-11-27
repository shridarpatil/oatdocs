---
title: Sidebar
description: The sidebar is generated from your folders. Order it with front matter, or write it out by hand.
order: 2
---

## Generated from folders

When `site.json` has no `sidebar`, oatdocs builds one from the content folder:

- Pages at the root of `content/` form the first group, which has no heading. `index` comes
  first.
- Each top-level folder becomes a group, headed by the folder name: `api-reference` becomes
  "Api reference". A folder's own `index.md` comes first in its group.
- Folders inside folders fold into their top-level group.

Within a group, pages are sorted by their `order` front matter, then by title. Pages without
an `order` come after those with one, so you can order just the few that matter.

## Naming and ordering groups

Add a `_group.json` to a folder to set its label, its position and whether it starts
collapsed:

```json
{ "label": "API Reference", "order": 3, "collapsed": true }
```

Groups without an `order` come after those with one, sorted by folder name. A collapsed group
still opens when you're on one of its pages.

## Writing it by hand

For full control, list the sidebar in `site.json`. This replaces the generated one.

```json
{
  "sidebar": [
    { "label": "Start here", "items": [
      { "label": "Introduction", "slug": "index" },
      { "label": "Install", "slug": "getting-started/install" }
    ]},
    { "label": "Internals", "collapsed": true, "items": [
      { "label": "Architecture", "slug": "internals/architecture" }
    ]}
  ]
}
```

A slug is a page's path under `content/` without the extension. If a slug has no page, the
build stops and names it, rather than publishing a broken link.

## Previous and next

The links at the bottom of each page follow the sidebar's order.
