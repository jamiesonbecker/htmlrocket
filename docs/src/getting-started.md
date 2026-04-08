---
title: Getting Started
description: How htmlRocket turns source files into clean URLs.
---
# Getting Started

htmlRocket expects a site to use these directories:

- `src/` for pages and assets
- `parts/` for reusable partials
- `final/` for generated output
- `htmlrocket/` for config and generated metadata

## Clean URLs

By default, htmlRocket rewrites pages into directory-style URLs:

```text
src/getting-started.md -> final/getting-started/index.html
src/about.html         -> final/about/index.html
src/blog/README.md     -> final/blog/index.html
```

That means you should usually link to pages like this:

```html
<a href="{{base_url}}getting-started/">Getting Started</a>
```

and not like this:

```html
<a href="{{base_url}}getting-started.html">Getting Started</a>
```

If you want flat output filenames instead, set:

```yaml
never_convert_index_to_subdirs: true
```

## Setup

To turn a directory into an htmlRocket site explicitly, run:

```sh
htmlrocket --setup
```

That creates the expected directories if they are missing and then starts the
watch loop.
