# IDEAS

This file now focuses on htmlRocket itself.

The broader distributed, agent-first, multi-tenant runtime direction looks like
a separate product and should not blur the purpose of this repository.

That broader work now starts here:

- [AGENT_PLATFORM_VISION.md](../AGENT_PLATFORM_VISION.md)

## What htmlRocket Is

htmlRocket should stay:

- static-first
- local-first
- simple to explain
- fast to rebuild
- easy to serve
- pleasant in development

The core loop is:

1. write files
2. build
3. watch
4. serve
5. reload

## What Still Belongs Here

These still look like strong fits for htmlRocket itself:

- dev-server polish
- watcher coalescing
- browser-visible build errors
- header/cache policy for dev vs serve
- graceful shutdown
- content graph / collection model for pages
- automatic menu generation
- static blog and publishing helpers
- deterministic build plugins
- lightweight dev-mode authoring helpers if they stay local-first

## What Does Not Need To Be Forced Into This Repo

These now look like a sibling-product direction rather than the next natural
phase of htmlRocket:

- multi-tenant orchestration
- multi-company control planes
- multi-domain / multi-TLS platform behavior by default
- distributed worker fabrics
- NATS-native runtime orchestration
- generalized prod request handling platform
- broad microservice / lambda / workers replacement scope
- agent-native multi-service coordination as the primary product story

## Current In-Repo Design Themes

### 1. Content Graph / Collections

Menus and blog helpers still look like one coherent feature family.

Likely normalized page metadata:

- source path
- output path
- title
- date
- draft
- tags
- nav label
- nav order
- section
- visibility flags

Likely direction:

- hybrid directory + front matter model
- directory gives defaults
- front matter refines and overrides

### 2. Static Publishing Conveniences

Strong future fits:

- menu generation
- section navigation
- blog indexes
- archive pages
- recent-post helpers
- related-post helpers
- RSS
- sitemap

These should remain static-first and deterministic.

### 3. Local Authoring Helpers

In-browser editing is still attractive, but only if it stays clearly in the
local/dev-authoring space.

Good constraints:

- local-only first
- dev-mode only first
- atomic saves
- rebuild after save
- clear source-of-truth rules

If this grows into a full collaborative/editor product, it probably belongs in
the sibling platform instead.

### 4. Plugin Surface

If htmlRocket gets plugins, the in-repo bias should stay small:

- build plugins first
- deterministic behavior
- metadata enrichment
- generated pages/collections
- maybe narrow dev-mode helpers later

The plugin system here should support htmlRocket's core loop, not turn the
project into a general distributed runtime.

## Near-Term Questions

- What is the smallest useful collection model for menus and blogs?
- Should watcher coalescing happen before broader content features?
- How much local authoring should live in htmlRocket before it becomes a
  different product?
- What is the smallest plugin surface that helps build/static publishing without
  changing the repo's identity?
