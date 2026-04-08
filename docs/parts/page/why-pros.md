htmlRocket is friendly to beginners, but that does not make it a toy.

<div class="journey-banner">
  <strong>Short version:</strong> htmlRocket is for people who want plain files,
  fast rebuilds, reusable layout pieces, and boring deploys without a giant toolchain.
</div>

## Why It Appeals To Pros

<div class="pro-grid">
  <div class="pro-card">
    <strong>No Node toolchain required</strong>
    You can build real static sites without bundlers, package managers, or frontend build orchestration.
  </div>
  <div class="pro-card">
    <strong>Fixed project shape</strong>
    `src/`, `parts/`, `final/`, and `htmlrocket/` are easy to understand and easy to teach.
  </div>
  <div class="pro-card">
    <strong>Fast whole-site rebuilds</strong>
    The tool stays simple because the rebuild model stays simple.
  </div>
  <div class="pro-card">
    <strong>Reusable page composition</strong>
    Parts and route shells are enough for a lot of docs, marketing, and content-heavy sites.
  </div>
  <div class="pro-card">
    <strong>Boring deployments</strong>
    Build into `final/`, ship that artifact, and keep production unsurprising.
  </div>
  <div class="pro-card">
    <strong>Easy to explain</strong>
    A small tool with a fixed mental model is easier for teams than a sprawling framework.
  </div>
</div>

## Good Use Cases

- docs sites
- marketing sites
- personal sites
- small company sites
- content-heavy static sites
- blogs and article archives
- sites where "simple, fast, and understandable" beats "maximally configurable"

## What htmlRocket Optimizes For

1. source files that look like normal files
2. whole-site builds that stay fast enough to be cheap
3. reusable layout pieces without a big template language
4. deploy workflows that look like syncing a directory, not operating a platform

## What It Deliberately Does Not Optimize For

- runtime CMS workflows
- multi-user editing
- a huge plugin ecosystem on day one
- bundling/transpilation pipelines
- abstracting away how the site is built

That is not a weakness. It is the reason the tool stays small and understandable.

## The Real Tradeoff

htmlRocket gives up some abstraction in exchange for:

- less machinery
- fewer moving parts
- easier debugging
- simpler docs
- cleaner onboarding

If you already know HTML and filesystems, that tradeoff can be a feature rather than a limitation.

## Related Pages

- [Deployment]({{base_url}}deployment/)
- [Example Site]({{base_url}}example-site/)
- [Parts And Layouts]({{base_url}}parts-and-layouts/)
- [Configuration]({{base_url}}configuration/)
