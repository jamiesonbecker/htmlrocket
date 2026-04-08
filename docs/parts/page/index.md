htmlRocket is a small Go static-site generator built around a few deliberate
choices:

- pages come from `src/`
- reusable pieces come from `parts/`
- the build output goes to `final/`
- changes trigger a full rebuild because the full rebuild is already fast

The engine loads parts into memory, converts Markdown where needed, and then
keeps replacing placeholders until the rendered content stops changing.

## Why It Feels Different

htmlRocket is simpler than most static-site generators on purpose.

- It does not try to be a CMS.
- It does not invent a deep theme system.
- It does not hide the output path rules.
- It does not do partial rebuild bookkeeping just to shave a few milliseconds.

That simplicity is a big part of why it stays fast and predictable.

## Core Concepts

### Clean URLs

By default, page outputs become directory-style URLs:

```text
src/getting-started.md -> final/getting-started/index.html
src/about.html         -> final/about/index.html
src/blog/README.md     -> final/blog/index.html
```

That means links should usually look like `/getting-started/`.

### Fixed-Point Parts

Parts are not expanded through runaway call-stack recursion. htmlRocket keeps
rewriting the current page content in memory until nothing changes anymore.

That means:

- parts can include other parts arbitrarily deeply
- circular references still settle because the system works over a finite set
  of already-loaded strings
- the important property is convergence, not stack depth

## Start Here

- Read [Getting Started]({{base_url}}getting-started/) for the directory layout
  and first build.
- Read [Example Site]({{base_url}}example-site/) for a concrete project shape.
- Read [Parts And Layouts]({{base_url}}parts-and-layouts/) for composition.
- Read [Deployment]({{base_url}}deployment/) for post-build automation ideas.
- Read [Sharp Edges]({{base_url}}sharp-edges/) for the behaviors most likely to
  surprise you later.
