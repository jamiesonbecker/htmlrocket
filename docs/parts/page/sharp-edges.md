htmlRocket is small and fast, but it is opinionated. These are the sharp edges
worth remembering.

## Clean URLs Are Default

If you forget the output rewrite rule, you will eventually link to
`/some-page.html` when the actual output is `/some-page/`.

## Front Matter Is Deliberately Narrow

The front-matter parser is optimized for simple key-value headers, not rich
YAML documents.

## Whole-Site Rebuilds Are Intentional

htmlRocket rebuilds the whole site on relevant source changes. That is not a
missing optimization; it is the design tradeoff.

The code stays simpler, and the full rebuild is already fast enough that the
incremental bookkeeping usually is not worth it.

> If the full build stops feeling cheap, that is the moment to measure before
> adding complexity.

## Part Names Are Absolute

There is no relative part lookup. Use the full dotted name from the `parts/`
root.

## Markdown And HTML Mix Freely

Markdown pages and Markdown parts are converted to HTML before placeholder
replacement. That is powerful, but it means you should be conscious about where
structural HTML begins and ends.
