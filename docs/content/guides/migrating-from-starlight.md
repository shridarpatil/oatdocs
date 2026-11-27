---
title: Migrating from Starlight
description: Move Astro Starlight docs to oatdocs and drop the npm toolchain.
order: 5
---

oatdocs reads Starlight's Markdown syntax, so most pages move over unchanged. The work is in
the setup around them.

## What carries over

- Markdown pages, tables and code blocks
- `:::note`, `:::tip`, `:::caution`, `:::danger` and `<Aside>`
- `<Card>`, `<CardGrid>`, `<LinkCard>`, `<Steps>`, `<Tabs>` and `<TabItem>`
- `.mdx` files, whose component `import` lines are dropped
- `title` and `description` front matter
- links that already include the base path
- images in `public/`, including `light-only` and `dark-only` screenshots

## Steps

<Steps>

1. Move the pages from `docs/src/content/docs/` to `docs/content/`. To leave them where they
   are, set `"content": "src/content/docs"` in `site.json` instead.

2. Create `docs/site.json` with the values from `astro.config.mjs`:

   ```json
   {
     "title": "My project",
     "description": "…",
     "base": "/my-project",
     "repo": "https://github.com/me/my-project"
   }
   ```

3. Bring the sidebar over. Starlight keeps it in `astro.config.mjs`. Either copy it into
   `site.json` as a `sidebar` list, which has nearly the same shape (see
   [Sidebar](/oatdocs/guides/sidebar/)), or add `order` and `label` front matter to the
   pages and a `_group.json` to each folder.

4. Point the theme at your app's stylesheet, if it uses Oat. See
   [Theming](/oatdocs/guides/theming/).

5. Replace the Node steps in your Pages workflow with Go. See
   [Deploying to GitHub Pages](/oatdocs/guides/github-pages/).

6. Remove `package.json`, `package-lock.json`, `astro.config.mjs`, `tsconfig.json`,
   `src/` and `node_modules/`.

</Steps>

## What needs editing

Anything that depends on Astro itself won't work in oatdocs:

- **Images imported in MDX**, like `import shot from '../assets/shot.png'` with
  `<img src={shot.src}>`. Move the image to `public/` and use a plain `<img src="/my-project/…">`.
- **Other Starlight components**, such as `<Badge>`, `<Icon>`, `<FileTree>` and `<Code>`.
- **Starlight-only front matter**, such as `hero`, `template: splash` and nested `sidebar:` keys.
- **Custom Astro components.**

Run `oatdocs serve` and look through the pages. Leftover component tags show up as plain text
or empty elements.
