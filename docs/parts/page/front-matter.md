htmlRocket supports a lightweight front-matter block at the top of a file.

```yaml
---
title: My Page
description: Short summary
---
```

Those key-value pairs become placeholders like `{{title}}` and
`{{description}}`.

## Important Constraint

This is intentionally a simple custom parser, not general YAML support.

It is best suited to straightforward single-line key-value pairs. That keeps
the implementation small and the hot path fast.

> Treat it as lightweight page metadata, not as a full document language.

## Replacement Order

The rendering order matters:

1. parts are expanded to a fixed point
2. page front matter is replaced
3. global front matter is replaced

That order is useful, but it also means you should document shared values
clearly so future-you does not have to rediscover the precedence rules.
