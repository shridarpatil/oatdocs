---
title: Writing pages
description: Front matter, Markdown, callouts, steps, tabs and cards.
order: 1
---

Pages are Markdown: CommonMark plus GitHub's extensions (tables, task lists, strikethrough,
autolinks). Headings get anchor IDs, and h2 and h3 headings appear under "On this page". Raw
HTML is allowed, since docs are written by you.

## Front matter

Start a page with a block of `key: value` lines between `---` markers:

```markdown
---
title: Deploying
description: Ship the site to GitHub Pages.
label: Deploy        # sidebar text; defaults to the title
order: 3             # position in its sidebar group
---
```

| Key | Used for |
|---|---|
| `title` | The page heading, the browser tab and search. Defaults to the file name. |
| `description` | The lead paragraph under the title, and the page's meta description. |
| `label` | Shorter sidebar text, when the title is long. |
| `order` | Sidebar position. Pages without one come after those with one. |

:::note
Front matter is flat `key: value` lines, not full YAML. Lists and nested keys aren't read.
This keeps oatdocs free of a YAML library.
:::

## Callouts

````markdown
:::note
Plain information.
:::

:::tip[Pin the version]
A custom title goes in square brackets.
:::
````

:::note
Plain information.
:::

:::tip[Pin the version]
A custom title goes in square brackets.
:::

:::caution
Something that can go wrong.
:::

:::danger
Something that loses data or breaks production.
:::

`<Aside type="caution" title="…">` … `</Aside>` does the same thing, for docs written for
Starlight.

## Steps

Wrap an ordered list in `<Steps>` to draw it as numbered steps:

````markdown
<Steps>

1. Install it.
2. Configure it.
3. Run it.

</Steps>
````

<Steps>

1. Install it.
2. Configure it.
3. Run it.

</Steps>

## Tabs

````markdown
<Tabs>
<TabItem label="Linux">

Run `make install`.

</TabItem>
<TabItem label="macOS">

Run `brew install …`.

</TabItem>
</Tabs>
````

<Tabs>
<TabItem label="Linux">

Run `make install`.

</TabItem>
<TabItem label="macOS">

Run `brew install …`.

</TabItem>
</Tabs>

## Cards

````markdown
<CardGrid>
  <Card title="Fast">
    Builds a 40-page site in a quarter of a second.
  </Card>
  <LinkCard title="Quickstart" description="Start here." href="/oatdocs/getting-started/quickstart/" />
</CardGrid>
````

<CardGrid>
  <Card title="Fast">
    Builds a 40-page site in a quarter of a second.
  </Card>
  <LinkCard title="Quickstart" description="Start here." href="/oatdocs/getting-started/quickstart/" />
</CardGrid>

## Rules for tags

- Put each tag, and each `:::` line, on a line of its own. A tag written on one line with its
  content, like `<Card title="x">text</Card>`, is left as plain HTML.
- Markdown works inside callouts, steps, tabs and cards.
- A callout or component left open at the end of a file is closed there, so it can't swallow
  the rest of the site.
- Nothing inside a code block is touched. To show this syntax in your docs, wrap it in a block
  with four backticks, as this page does.

## Images

Put images in `public/` and link them with the base path:

```markdown
![Dashboard](/my-project/images/dashboard.png)
```

To show a different screenshot in light and dark mode, give the images the classes
`light-only` and `dark-only`:

```html
<img src="/my-project/images/dash-light.png" alt="Dashboard" class="light-only" />
<img src="/my-project/images/dash-dark.png" alt="Dashboard" class="dark-only" />
```

## Code

Fenced code blocks are highlighted when the site is built, in the language named after the
backticks (` ```go `, ` ```bash `, ` ```json `, and so on). An unknown language is shown as
plain text. Text that doesn't fit the language, such as a `POST /path` line above a JSON body,
is shown plain rather than marked as an error.

## MDX files

`.mdx` files are read as Markdown. Their `import` lines are dropped, since the components above
are built in. Other MDX features, such as JavaScript expressions and imported components,
aren't supported.
