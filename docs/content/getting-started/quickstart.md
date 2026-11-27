---
title: Quickstart
description: Build and preview a docs site in a minute.
order: 1
---

You need Go 1.25 or newer. oatdocs runs with `go run`, so there is nothing to install globally.

<Steps>

1. Create a page. Pages live in `docs/content/`:

   ```bash
   mkdir -p docs/content
   printf -- '---\ntitle: Hello\n---\n\nMy first page.\n' > docs/content/index.md
   ```

2. Start the preview server:

   ```bash
   go run github.com/shridarpatil/oatdocs@v0.2.0 serve docs
   ```

   Open http://localhost:4321/. The site rebuilds whenever you save a file; refresh the
   browser to see the change.

3. Add more pages. Each Markdown file is a page, and each folder becomes a sidebar group:

   ```
   docs/content/
     index.md
     getting-started/
       install.md
     guides/
       deploy.md
   ```

4. Build the site for publishing:

   ```bash
   go run github.com/shridarpatil/oatdocs@v0.2.0 build docs
   ```

   The output goes to `docs/dist/`. Upload that folder to any static host, or follow
   [Deploying to GitHub Pages](/oatdocs/guides/github-pages/).

</Steps>

:::tip[Pin the version]
Always run a tagged version, like `@v0.1.1`, not `@latest`. Your docs then build the same way
every time, and Go's checksum database verifies the source you download.
:::

## Hosting under a sub-path

GitHub Pages serves project sites at `https://<user>.github.io/<repo>/`. Tell oatdocs about
the prefix in `docs/site.json`:

```json
{ "title": "My project", "base": "/my-project" }
```

Every link and asset then starts with `/my-project/`. See [Configuration](/oatdocs/reference/configuration/)
for every setting.
