# Jellystics website

The Jellystics website: a landing page and the full documentation, in English, French and Spanish.
It is a small home-made static site: `build.mjs` turns the Markdown files of `content/` into HTML with the
templates of `src/`. No documentation framework.

```bash
pnpm install
pnpm dev      # build, watch and serve on http://localhost:4173/jellystics/
pnpm build    # write the site to dist/
```

`SITE_BASE` sets the base path (default `/jellystics/`, the GitHub Pages path). Use `SITE_BASE=/` for a custom domain.

## Layout

```
content/<lang>/nav.json         sections and page order of the documentation (titles translated)
content/<lang>/docs/<section>/<page>.md
content/<lang>/strings.json     interface strings and landing page copy
src/                            templates, styles and browser scripts
public/                         copied as is (logo, screenshots, images)
tools/screenshots/              demo data and the script that takes the screenshots
```

English is the reference language. A page missing in French or Spanish falls back to the English one.

## Writing a page

Every page starts with a frontmatter:

```markdown
---
title: Install Jellystics
description: Run Jellystics and its database with Docker Compose, step by step.
---
```

`title` is the page title (h1, browser tab, menus). `description` is one sentence: it is shown under the title and
used by search, social cards and `llms.txt`. Do not repeat the title as a `#` heading: start with text, then `##`
sections (they make the "On this page" outline).

### Links

Link to other pages with their path without language: `[install the plugin](/docs/plugin/install)`. The build adds
the base path and the language, and fails on a link to a page that does not exist. Anchors work:
`/docs/plugin/install#update-the-plugin`.

### Screenshots

```markdown
![Overview page](shot:overview "The overview page with the period comparison on.")
```

`shot:<name>` resolves to `public/screenshots/<lang>/<name>.jpg` (English as a fallback). The title becomes the
caption. Click to zoom. Available names are listed in `tools/screenshots/shots.json`.

Other images: put them in `public/images/` and use `![Alt](/images/file.svg)`.

### Callouts

```markdown
::: tip Optional title
A good practice.
:::

::: note
Context worth knowing.
:::

::: warning
Something that can go wrong.
:::

::: danger
Data loss or security.
:::
```

### Steps

```markdown
::: steps
### Download the compose file
Text, code, screenshots…

### Start the containers
…
:::
```

Each `###` inside becomes a numbered step.

### Tabs

```markdown
::: tabs
@tab Docker Compose
…
@tab Docker run
…
:::
```

### Cards

```markdown
::: cards
- [Install Jellystics](/docs/getting-started/install) Run the dashboard and its database.
- [Install the plugin](/docs/plugin/install) Precise tracking from inside Jellyfin.
:::
```

### Code

Fenced code blocks get syntax highlighting and a copy button. Add a file name with `title`:

````markdown
```yaml title="docker-compose.yml"
services:
  jellystics:
    image: ghcr.io/jellystics/jellystics:latest
```
````

Interface paths are written in bold with arrows: **Settings → Tasks**. Keys with `<kbd>`: <kbd>Ctrl</kbd> <kbd>K</kbd>.

## For LLMs

Every documentation page has a **Copy page** button (Markdown) and links to open it in ChatGPT or Claude. The build
also writes:

- `/<page>.md` next to each page: its Markdown source;
- `/llms.txt`: the index of the documentation;
- `/llms-full.txt`: the whole English documentation in one file (`/fr/llms-full.txt`, `/es/llms-full.txt` for the
  other languages).
