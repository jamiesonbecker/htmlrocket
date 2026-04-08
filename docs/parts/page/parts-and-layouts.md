Parts are reusable pieces of your site.

<div class="friendly-note">
  The easiest way to think about a part is: "a chunk of HTML I want to reuse."
</div>

If you have:

```text
parts/header.html
```

you can use it in a page with:

```html
&#123;&#123;header&#125;&#125;
```

<div class="step-strip">
  <div class="step-card">
    <strong>Make a part</strong>
    Put reusable HTML in <code>parts/</code>.
  </div>
  <div class="step-card">
    <strong>Use the name</strong>
    Drop <code>&#123;&#123;header&#125;&#125;</code> into a page.
  </div>
  <div class="step-card">
    <strong>Build</strong>
    htmlRocket swaps the tag for the part content.
  </div>
</div>

## More Examples

If you have:

```text
parts/forms/signin.html
```

you can use:

```html
&#123;&#123;forms.signin&#125;&#125;
```

<div class="path-example">
  <div class="path-row">
    <code>parts/forms/signin.html</code>
    <span class="arrow">→</span>
    <code>&#123;&#123;forms.signin&#125;&#125;</code>
  </div>
</div>

## A Nice Beginner Pattern

- put full pages in `src/`
- put shared pieces in `parts/`
- use parts for headers, footers, and repeated blocks

## Example Layout Style

A page shell can be very small:

```html
---
title: About
---
&#123;&#123; site.doc-begin &#125;&#125;
&#123;&#123; page.about &#125;&#125;
&#123;&#123; site.doc-end &#125;&#125;
```

Then the longer page content can live in a Markdown part such as
`parts/page/about.md`.

## One Important Rule

Part names are always based on the full path from `parts/`.

That means:

```text
parts/forms/signin.html -> &#123;&#123; forms.signin &#125;&#125;
```

There is no relative lookup.

> The easiest way to think about parts is “simple includes for repeated pieces.”

<div class="cheer-grid">
  <div class="cheer-card">
    <strong>Great parts</strong><br>
    Headers, footers, nav bars, callout boxes, and page wrappers.
  </div>
  <div class="cheer-card">
    <strong>Keep names simple</strong><br>
    Flat names are easier to remember than deep dotted paths.
  </div>
</div>
