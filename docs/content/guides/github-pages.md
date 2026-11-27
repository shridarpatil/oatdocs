---
title: Deploying to GitHub Pages
description: Build with GitHub Actions and publish to Pages.
order: 4
---

<Steps>

1. Set the base path. Project sites live at `https://<user>.github.io/<repo>/`, so tell oatdocs
   about the prefix in `docs/site.json`:

   ```json
   { "title": "My project", "base": "/my-project" }
   ```

2. Add `.github/workflows/pages.yml`:

   ```yaml
   name: docs
   on:
     push:
       branches: [main]
       paths: ["docs/**", ".github/workflows/pages.yml"]
     workflow_dispatch:

   permissions:
     contents: read

   concurrency:
     group: pages
     cancel-in-progress: true

   jobs:
     build:
       runs-on: ubuntu-latest
       steps:
         - uses: actions/checkout@v5
         - uses: actions/setup-go@v6
           with: { go-version: stable, cache: false }
         - uses: actions/configure-pages@v6
         - run: go run github.com/shridarpatil/oatdocs@v0.1.1 build docs
         - uses: actions/upload-pages-artifact@v5
           with: { path: docs/dist }

     deploy:
       needs: build
       runs-on: ubuntu-latest
       permissions:
         pages: write
         id-token: write
       environment:
         name: github-pages
         url: ${{ steps.deployment.outputs.page_url }}
       steps:
         - id: deployment
           uses: actions/deploy-pages@v5
   ```

3. In the repository's **Settings → Pages**, set **Source** to **GitHub Actions**.

4. Push to `main`. The site appears at `https://<user>.github.io/<repo>/`.

</Steps>

oatdocs writes a `.nojekyll` file, so GitHub serves the files as-is, and a `404.html` that
GitHub shows for missing pages.

## Rebuilding when the app's theme changes

If the docs use your app's stylesheets through `css` or `tokens`, a commit that only changes
those files won't match `docs/**`. Add them to `paths` so the published docs pick up theme
changes:

```yaml
paths:
  - "docs/**"
  - "frontend/src/assets/theme.css"
  - "frontend/src/assets/fonts.css"
  - ".github/workflows/pages.yml"
```

## Other hosts

`docs/dist/` is plain static files. Netlify, Cloudflare Pages, S3 or any web server can host it.
Set `base` to the path the site lives under, or leave it out for a site at the root of a domain.
