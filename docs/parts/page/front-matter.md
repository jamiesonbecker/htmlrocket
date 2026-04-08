Front matter is a small block of page information at the top of a file.

```yaml
---
title: My Page
description: Short summary
---
```

Those values become placeholders like `{{title}}` and `{{description}}`.

<div class="friendly-note">
  Think of front matter as the small label on the page, not the whole page.
</div>

## What It Is Good For

- page titles
- short descriptions
- dates
- small pieces of page metadata

## Keep It Simple

htmlRocket is best with short single-line values.

This is not meant to be a giant data format. It is page metadata.

> Treat it as lightweight page metadata, not as a full document language.

## What Happens Next

<div class="step-strip">
  <div class="step-card">
    <strong>1. Parts first</strong>
    Reusable pieces are expanded until the page settles down.
  </div>
  <div class="step-card">
    <strong>2. Page values</strong>
    Things like <code>{{title}}</code> are filled in.
  </div>
  <div class="step-card">
    <strong>3. Global values</strong>
    Site-wide values like <code>{{base_url}}</code> are filled in.
  </div>
</div>

When htmlRocket builds a page:

1. parts are expanded to a fixed point
2. page front matter is replaced
3. global front matter is replaced

Most of the time, you do not need to think hard about that order. Just remember
that page values can fill in things like `{{title}}` after the layout pieces are
already in place.
