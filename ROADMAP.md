# htmlRocket Roadmap

This roadmap is here to keep htmlRocket ambitious without letting it become a pile of unrelated products.

There is now also a separate broader-platform direction under discussion. That
work should tighten htmlRocket's definition, not dilute it. If a feature starts
pulling toward distributed multi-tenant runtime-platform behavior, that likely
belongs in a sibling product rather than in htmlRocket itself.

The core idea should stay simple:

- one binary
- fixed project layout
- fast whole-site rebuilds
- easy enough for beginners
- powerful enough to grow with people

htmlRocket should feel more like "the easiest way to make and serve a static site" than "a framework you have to learn first."

## Product Direction

The default experience should favor beginners.

That means the normal mode should eventually be:

- build the site
- watch for changes
- serve the built output
- make the URL obvious

In other words, htmlRocket should move toward a dev experience closer to Vite, but for static sites and plain HTML.

The beginner story should be:

1. run one command
2. open the printed URL
3. edit files
4. refresh and keep going

The advanced story should come later:

1. keep using the same tool
2. add production-serving or deployment features when needed
3. do not force production complexity into the beginner path

## Guiding Rules

- Dev-first beats prod-first.
- A built-in local server is a strong fit.
- Whole-site rebuilds remain intentional unless measurement proves otherwise.
- The server should serve built files, not become a second rendering engine.
- htmlRocket should not try to become WordPress, Caddy, Vite, and Hugo at the same time.
- Advanced features should be additive and easy to ignore.
- Newbies should be able to get a public-looking site quickly without understanding reverse proxies.

## Near-Term Direction

### 1. Built-In Static Server

This is the next major feature.

htmlRocket should gain a built-in HTTP server that serves `final/`.

Recommended direction:

- default mode eventually becomes `build + watch + serve`
- bind on `0.0.0.0:8080` by default
- print the exact URL clearly
- optionally open the browser automatically later

Why `0.0.0.0:8080`:

- it is beginner-friendly
- it matches the mental model of "I started a web server"
- it works across a LAN for testing on phones/tablets
- Python and similar beginner-friendly tools often expose publicly too
- ports above 1024 avoid root requirements

The built-in server should:

- serve from `final/`
- understand directory-style URLs like `/about/`
- serve `index.html` automatically
- not expose directory listings by default
- keep behavior as close as possible to a real static host

### 2. Default CLI Shape

The CLI should move in this direction:

- `htmlrocket`
  build, watch, and serve
- `htmlrocket --once`
  build once and exit
- `htmlrocket --setup`
  create starter folders/files, then build/watch/serve
- `htmlrocket --setup --once`
  create starter folders/files, build once, exit

Possible future explicit forms:

- `htmlrocket serve`
- `htmlrocket build`
- `htmlrocket dev`

But the default command should stay the most beginner-friendly path.

### 3. Live Reload

The built-in server should eventually include live reload for development.

Important constraint:

- live reload should be a dev-server feature, not a mutation of output files on disk

There is already interest in using a custom smoother JS reloader with a visible status indicator. That is a good fit. The longer-term direction should be:

- inject the dev reloader only while serving in dev mode
- show a clear "watching" state in the browser
- stream file-change information from the backend
- later support richer dev events, not just reload

This can become a major strength of htmlRocket if it stays focused on static-site development rather than expanding into a generic JS tooling layer.

## Production Direction

Production should come second, not first.

The core production story should eventually be:

- static output is still the source of truth
- the same binary can optionally serve it
- deployments stay simple

### 1. HTTP Serving First

Before touching automatic TLS, htmlRocket should be a solid HTTP static server with:

- correct clean URL behavior
- sane cache/header defaults
- no directory listings by default
- clear logs
- simple host/port configuration

### 2. Privileged Ports

If a user wants `:80` or `:443`, there are two realistic paths:

- `setcap` on the binary
- start privileged, bind the socket, then drop privileges

Dropping privileges after bind is the cleaner long-term design if htmlRocket grows into a more complete production server. It keeps setup simpler for normal users and avoids teaching `setcap` as the only answer.

That said, both options should be documented:

- easy practical answer: `setcap`
- stronger server design answer: bind then drop privileges

### 3. TLS Later

Automatic TLS and certificate management should be deferred until the plain HTTP server is solid.

There is a lot of long-term potential here, especially given prior experience with TLS automation and proxy orchestration, but this should not be the first production milestone.

The order should be:

1. good dev server
2. good plain HTTP static server
3. production ergonomics
4. TLS and certificate automation

This avoids turning a simple static-site tool into a half-finished reverse proxy too early.

## Blog And Publishing Features

Blog-style publishing features are a strong fit as long as they remain static-first.

Good future publishing features:

- draft posts
- dated posts
- tags and categories
- archive pages
- blog index pages
- pagination
- RSS generation
- sitemap generation
- social/meta tag helpers
- recent-post and related-post helpers

The right model is "WordPress conveniences without runtime CMS complexity."

Bad fit for htmlRocket:

- database-backed admin
- multi-user CMS
- comments system built into the core
- dynamic server-side app behavior

## Plugins

Plugins are promising, but only if designed as a small extension surface.

The right kind of plugin system would support things like:

- pre-build hooks
- metadata enrichment
- generated auxiliary pages
- post-build hooks
- deployment helpers

That could later grow into more advanced concepts, including sandboxed endpoints or automation surfaces, but the first plugin model should stay tiny and predictable.

The wrong kind of plugin system would turn htmlRocket into:

- a general application platform
- a request-time middleware stack
- an unbounded runtime ecosystem

If plugin work happens, it should start with deterministic build-time hooks.

If broader build/dev/prod runtime plugins become important, that likely points
to the sibling platform direction rather than to unlimited growth inside
htmlRocket itself.

## Recommended Phases

### Phase 1: Dev Server

- refactor build/watch logic into reusable pieces
- add built-in static file server for `final/`
- default to `0.0.0.0:8080`
- make the default mode serve, not just watch
- print the URL clearly

### Phase 2: Better Dev UX

- integrate the custom JS reloader
- add browser-visible watcher status
- stream file-change events from backend to browser
- add optional browser auto-open

### Phase 3: Publishing Conveniences

- drafts
- dated posts
- tags
- RSS
- sitemap
- archive/index helpers

### Phase 4: Production Static Serving

- better headers/logging/config
- explicit production docs
- privileged-port strategy
- bind-then-drop-privileges design

### Phase 5: TLS Automation

- certificate management
- automatic HTTPS
- careful scope control so htmlRocket does not become a generic proxy stack

### Phase 6: Minimal Plugin System

- deterministic build-time hooks
- page generation helpers
- deployment integrations
- maybe later: sandboxed endpoint ideas, but only if the core stays clean

## Explicit Non-Goals For Now

- no bundler or JS build pipeline
- no npm-style dependency story
- no full CMS/editor
- no database requirement
- no giant theme abstraction layer
- no request-time dynamic templating system
- no premature reverse-proxy feature creep

## Decision Summary

The next major move should be:

1. make htmlRocket serve by default
2. make that experience excellent for beginners
3. add live reload and dev feedback
4. only then grow toward production and publishing features

If htmlRocket keeps that order, it can become a very strong "old web, modern workflow" tool without losing its simplicity.
