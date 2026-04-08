Here is a realistic small-site shape:

```text
src/
  index.html
  pricing.md
  contact.html
  guide.css
  images/logo.png

parts/
  site/header.html
  site/footer.html
  page/home.md
  page/pricing.md
  page/contact.md

htmlrocket/
  config.yaml
```

## Route Shells

Keep route shells in `src/`. They define metadata and decide which parts are
assembled for that URL.

Example `src/pricing.html`:

```html
---
title: Pricing
description: Plans and billing details.
---
{{site.doc-begin}}
{{page.pricing}}
{{site.doc-end}}
```

## Shared Chrome

Put the repeated frame in `parts/site/`:

- header
- nav
- footer
- wrappers like `doc-begin` and `doc-end`

That keeps page shells thin and keeps changes localized.

## Markdown For Actual Prose

Longer content reads better in Markdown parts:

```text
parts/page/pricing.md
parts/page/faq.md
parts/page/about.md
```

That lets you write docs and marketing copy naturally while still composing the
final page out of reusable parts.

> The practical pattern is: HTML for structure, Markdown for prose.

## Assets

Files like `guide.css`, images, PDFs, and downloads can live under `src/` and
will be copied through to `final/`.

## What This Buys You

- explicit routing
- reusable page chrome
- Markdown-authored content where it helps
- clean URLs without extra machinery
