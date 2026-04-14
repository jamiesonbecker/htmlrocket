# Refactor Handoff

This file is a continuity note for the upcoming module split/refactor.

It exists so work can resume from a different directory or fresh session
without relying on conversational memory.

## Current Product Boundary

htmlRocket should remain:

- static-first
- local-first
- simple to explain
- fast to rebuild
- pleasant to develop with

The intended core loop is:

1. write files
2. build
3. watch
4. serve
5. reload

Important boundary:

- htmlRocket is **not** supposed to become the whole distributed application
  platform
- the broader multi-tenant / agent-first / NATS-native / build-dev-prod unified
  runtime idea is now treated as a **sibling product direction**

That broader work was moved out into:

- [`../AGENT_PLATFORM_VISION.md`](../AGENT_PLATFORM_VISION.md)

If a future feature starts pushing hard toward:

- distributed worker fabrics
- multi-tenant orchestration
- generalized prod request handling
- multi-domain / multi-TLS platform-by-default behavior
- agent-native multi-service orchestration

then it probably belongs in the sibling platform discussion, not in
htmlRocket core.

## What Was Actually Implemented

The repo is no longer just a monolithic builder. It now has an initial split of
responsibilities across files:

- [`main.go`](./main.go)
  still contains most of the build pipeline and file processing logic
- [`cli.go`](./cli.go)
  command parsing, setup/scaffolding behavior, command selection
- [`app.go`](./app.go)
  top-level runtime flow for build/dev/serve
- [`watcher.go`](./watcher.go)
  filesystem watching and rebuild trigger loop
- [`devserver.go`](./devserver.go)
  built-in HTTP server, clean URL behavior, SSE live reload endpoint, HTML
  injection behavior
- [`dev_reload.js`](./dev_reload.js)
  dev-mode browser helper used by the built-in server
- [`fsutil.go`](./fsutil.go)
  atomic tmpfile-write-then-rename helpers

## Current Behavior To Preserve

### CLI Shape

Current commands/flags:

- `htmlrocket` or `htmlrocket dev`
  build, watch, and serve
- `htmlrocket build`
  build once and exit
- `htmlrocket serve`
  serve the existing `final/` directory
- `--setup`
  scaffold expected folders/files
- `--once`
  one-shot build behavior
- `--host`
  bind host for built-in server
- `--port`
  bind port for built-in server
- `--no-live-reload`
  disable injected browser reload helper

Important behavior:

- `serve --setup` is intentionally rejected
- `serve --once` is intentionally rejected
- default mode is dev-mode, not watch-only

### Server Behavior

The built-in server currently:

- serves from `final/`
- resolves clean URLs like `/about/` to `final/about/index.html`
- does not expose directory listings
- injects the dev reload client only into served HTML responses
- does **not** mutate files on disk for dev reload

### Live Reload Behavior

Current dev-mode reload behavior:

- HTML/Markdown/JS/parts changes trigger full page reload after successful rebuild
- CSS changes from `src/` try to update in place by swapping the stylesheet URL
- browser badge shows lifecycle states such as:
  - connecting
  - watching
  - building
  - build error
  - reloading

Live reload is implemented through:

- SSE endpoint in [`devserver.go`](./devserver.go)
- injected script in [`dev_reload.js`](./dev_reload.js)

### Atomic Write Policy

This is important and should not regress.

Current rule:

- publication writes should use tmp-file-then-rename behavior

Helpers live in:

- [`fsutil.go`](./fsutil.go)

This is used for:

- generated page writes
- copied assets
- `htmlrocket/config.yaml`
- `htmlrocket/frontmatters.yaml`
- scaffolded `README.md`
- scaffolded `.gitignore`

If new write paths appear during refactor, they should follow the same model.

## Refactor Direction

The next major coding task is a larger module split. The goal should be:

- cleaner boundaries
- smaller files
- easier tests
- no user-visible regression

The right move is **not** to redesign the product during the refactor.

The refactor should mostly separate concerns that are already present.

### Suggested Module Boundaries

These are suggested package or file-group boundaries, not hard rules.

#### 1. CLI / Command Selection

Responsibilities:

- parse args
- validate command combinations
- setup/scaffold behavior
- usage/help text
- runtime option normalization

Likely source:

- mostly from [`cli.go`](./cli.go)

#### 2. Build Pipeline

Responsibilities:

- site config read/write/defaulting
- source discovery
- part loading
- front matter parsing
- placeholder replacement
- markdown conversion
- output filename generation
- cleanup of old outputs
- post-build command execution

Likely source:

- most of [`main.go`](./main.go)

This is probably the highest-value split.

#### 3. File Publication / Filesystem Utilities

Responsibilities:

- atomic writes
- atomic copy
- maybe future temp/cache helpers

Likely source:

- [`fsutil.go`](./fsutil.go)

#### 4. Watcher

Responsibilities:

- file watch setup
- ignore rules
- event coalescing later
- rebuild trigger loop

Likely source:

- [`watcher.go`](./watcher.go)

#### 5. Dev Server

Responsibilities:

- HTTP file serving
- clean URL resolution
- no directory listings
- HTML response injection
- SSE endpoint
- dev reload event stream

Likely source:

- [`devserver.go`](./devserver.go)
- [`dev_reload.js`](./dev_reload.js)

#### 6. Runtime Coordination

Responsibilities:

- `build`
- `dev`
- `serve`
- rebuild -> notify browser flow
- path-aware reload hints

Likely source:

- [`app.go`](./app.go)

### Important Refactor Constraint

Do not treat the refactor as permission to expand scope into the sibling
platform vision. Keep htmlRocket tight while refactoring.

## Near-Term In-Repo Design Biases

These are still considered good fits for htmlRocket itself:

- watcher coalescing / debounce
- better browser-visible build errors
- dev vs serve header/cache policy
- graceful shutdown
- collection/content graph for pages
- automatic menu generation
- static blog helpers
- deterministic build plugins
- possibly narrow local/dev authoring helpers

Current bias for menus/blog:

- they probably converge into one collection/content-graph model
- hybrid directory + front matter model is preferred
- directory gives defaults
- front matter refines and overrides

Current bias for editing:

- attractive, but should remain local/dev-first if brought into htmlRocket
- if it grows into a broader collaborative/editor/runtime story, it likely
  belongs in the sibling platform discussion instead

## Plugin Direction For htmlRocket

Important: plugin thinking changed over time.

The broader platform discussion explored:

- build plugins
- dev plugins
- prod plugins
- managed workers
- pools
- NATS as a possible runtime fabric

But for **htmlRocket itself**, the current in-repo bias remains smaller:

- build plugins first
- deterministic behavior first
- metadata enrichment
- generated pages / collections
- maybe narrow dev helpers later

htmlRocket plugin work should support the static-first core loop.

The much broader worker/runtime/plugin platform direction was intentionally moved
out to:

- [`../AGENT_PLATFORM_VISION.md`](../AGENT_PLATFORM_VISION.md)

## Tests / Verification

Recent work added tests around:

- CLI shape
- built-in dev server behavior
- clean URLs
- no directory listing behavior
- path traversal rejection
- live reload script behavior
- atomic tmpfile write/copy behavior
- reload hint behavior

Primary verification command used recently:

```sh
env GOCACHE=/tmp/go-build-cache CGO_ENABLED=0 go test ./... -timeout 120s
```

That command is worth preserving during the refactor so changes can be checked
incrementally.

## If Restarting Work Later

Recommended reading order when resuming:

1. [`README.md`](./README.md)
2. [`ROADMAP.md`](./ROADMAP.md)
3. [`IDEAS.md`](./IDEAS.md)
4. this file
5. [`../AGENT_PLATFORM_VISION.md`](../AGENT_PLATFORM_VISION.md) if the thought
   process starts drifting into broader platform scope

## Bottom Line

For the refactor:

- split modules by responsibility
- preserve current behavior
- keep atomic writes
- keep the dev server and live reload behavior intact
- keep htmlRocket's static-first/local-first identity intact
- do not accidentally turn the refactor into a product redefinition
