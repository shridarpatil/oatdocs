---
title: Introduction
description: A small static documentation generator for Go projects, styled with Oat. No npm.
---

oatdocs turns a folder of Markdown into a documentation site: a sidebar, an "On this page"
list, code highlighting, light and dark mode, search, and previous/next links. The result is a
folder of plain static files you can host on GitHub Pages or anywhere else.

This site is built with oatdocs, using its default theme.

## Why it exists

Popular docs toolchains run on npm. Astro with Starlight, for example, installs around 290
packages to turn Markdown into HTML. Every one of them is code you trust to run on your machine
and in CI.

oatdocs does the same job as one Go program with three dependencies. It is small enough to read
from end to end.

| Module | What it does |
|---|---|
| `github.com/yuin/goldmark` | Markdown (CommonMark + GitHub Flavored Markdown). It has no dependencies of its own. |
| `github.com/alecthomas/chroma/v2` | Code highlighting, done at build time. |
| `github.com/dlclark/regexp2/v2` | The regular-expression engine chroma's highlighters use. |

The [Oat](https://oat.ink) CSS and JavaScript are copied into oatdocs at a pinned version and
built into the program, so there is nothing else to install.

## What you get

<CardGrid>
  <Card title="No configuration needed">
    Put Markdown in docs/content and run it. The sidebar is generated from your folders.
  </Card>
  <Card title="Starlight-compatible Markdown">
    Callouts, Steps, Tabs and Cards use Starlight's syntax, so existing docs move over unchanged.
  </Card>
  <Card title="Your app's theme">
    Point oatdocs at your app's Oat theme. The docs pick up its colours and fonts, and stay in sync.
  </Card>
  <Card title="Works without JavaScript">
    Pages, the sidebar, code highlighting and navigation are plain HTML. Only search and tabs need JS.
  </Card>
</CardGrid>

## Next steps

<CardGrid>
  <LinkCard title="Quickstart" description="Build and preview your first docs site in a minute." href="/oatdocs/getting-started/quickstart/" />
  <LinkCard title="Writing pages" description="Front matter, callouts, steps, tabs and cards." href="/oatdocs/guides/writing-pages/" />
  <LinkCard title="Theming" description="Use your app's colours and fonts in the docs." href="/oatdocs/guides/theming/" />
  <LinkCard title="Migrating from Starlight" description="Move existing Astro Starlight docs over." href="/oatdocs/guides/migrating-from-starlight/" />
</CardGrid>
