htmlRocket is for people who want to build a static site with normal HTML,
lightweight Markdown, and reusable partials without buying into a giant theme
system or framework.

You write pages in `src/`, keep reusable pieces in `parts/`, and htmlRocket
builds the final site into `final/`.

If you are comfortable writing HTML already, the mental model is simple:

- `{{header}}` works like an include
- Markdown pages become HTML
- normal files like CSS and images are copied through
- page URLs come out clean by default
- the rebuild is fast enough that you usually do not have to think about it

## Why People Like It

htmlRocket stays attractive because it removes a lot of common static-site
friction:

- no framework-shaped template language to learn
- no content pipeline maze
- no mystery around where files come from or where they go
- no need to wait around for a complicated local build

It is deliberately small, direct, and fast.

## What You Actually Do

### Write Page Shells

Pages usually look like this:

```html
---
title: Home
description: Welcome to my site.
---
{ {site.doc-begin} }
{ {page.home} }
{ {site.doc-end} }
```

The example uses spaced braces so the docs site does not render the placeholders
while showing them.

### Reuse Parts

Parts are just reusable snippets of HTML or Markdown. If you have
`parts/site/header.html`, you can include it with
`{ {site.header} }` in the same shorthand style shown above.

### Get Clean URLs

By default, htmlRocket rewrites page-style outputs into directory-style URLs:

```text
src/getting-started.md -> final/getting-started/index.html
src/about.html         -> final/about/index.html
src/blog/README.md     -> final/blog/index.html
```

So links usually look like `/getting-started/`, not
`/getting-started.html`.

## Under The Hood, Without The Scary Version

htmlRocket loads parts into memory, converts Markdown where needed, and keeps
replacing placeholders until the rendered page stops changing.

That sounds more exotic than it feels in practice. For an HTML author, the
important result is just:

- parts can contain other parts
- deep composition still works
- rebuilds stay fast

You only need the deeper internals if you want them.

## Start Here

- Read [Getting Started]({{base_url}}getting-started/) for the directory layout
  and first build.
- Read [Install]({{base_url}}install/) for `go build`, `go install`, and the
  hosted Linux binary.
- Read [Example Site]({{base_url}}example-site/) for a concrete project shape.
- Read [Parts And Layouts]({{base_url}}parts-and-layouts/) for composition.
- Read [Deployment]({{base_url}}deployment/) for post-build automation ideas.
- Read [Sharp Edges]({{base_url}}sharp-edges/) for the behaviors most likely to
  surprise you later.
