Parts live under `parts/` and are available through placeholder names derived
from their path.

Examples:

```text
parts/header.html                -> {{header}}
parts/forms/signin.html          -> {{forms.signin}}
parts/docs/chrome/doc-begin.html -> {{docs.chrome.doc-begin}}
```

## How Expansion Works

htmlRocket loads every part into memory and then repeatedly replaces matching
placeholders in the current page until the rendered page stops changing.

That gives you deep composition without turning templating into a framework.

> The sweet spot is explicit composition, not clever magic.

## Layout Pattern

A practical pattern is:

- keep route shells in `src/`
- keep shared wrappers in `parts/site/`
- keep long prose in Markdown parts under `parts/page/`

For example, a page shell can look like this:

```html
---
title: Getting Started
description: First steps with htmlRocket.
---
{{site.doc-begin}}
{{page.getting-started}}
{{site.doc-end}}
```

and the page prose itself can live in `parts/page/getting-started.md`.

## Absolute Part Names

Part names are always absolute from the `parts/` root. There is no relative
lookup. That keeps replacement fast and simple.
