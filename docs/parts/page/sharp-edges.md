htmlRocket is friendly, but it does have a few rules worth remembering.

<div class="friendly-note">
  None of these are scary. They are just the rules you learn once and then keep using.
</div>

## 1. Clean URLs Are On By Default

If you forget the output rewrite rule, you will eventually link to
`/some-page.html` when the actual output is `/some-page/`.

<div class="path-example">
  <div class="path-row">
    <code>src/some-page.html</code>
    <span class="arrow">→</span>
    <code>final/some-page/index.html</code>
  </div>
</div>

## 2. Front Matter Is Small On Purpose

Front matter is for short page values like titles and descriptions, not giant
data structures.

## 3. Whole-Site Rebuilds Are Normal

htmlRocket rebuilds the whole site on relevant source changes. That is not a
missing optimization; it is the design tradeoff.

The code stays simpler, and the full rebuild is already fast enough that the
incremental bookkeeping usually is not worth it.

> If the full build stops feeling cheap, that is the moment to measure before
> adding complexity.

## 4. Part Names Use Their Full Path

There is no relative part lookup. Use the full dotted name from the `parts/`
root.

## 5. Markdown And HTML Can Mix

Markdown pages and Markdown parts are converted to HTML before placeholder
replacement. That is powerful, but it means you should be conscious about where
structural HTML begins and ends.

<div class="cheer-grid">
  <div class="cheer-card">
    <strong>Easy rule</strong><br>
    Use Markdown for page writing and HTML for wrappers and layout pieces.
  </div>
  <div class="cheer-card">
    <strong>Easy reminder</strong><br>
    If a page feels confusing, simplify the wrapper or move content into a part.
  </div>
</div>
