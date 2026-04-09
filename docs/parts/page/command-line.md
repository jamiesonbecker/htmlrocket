htmlRocket now has a small command shape:

- `htmlrocket` or `htmlrocket dev`
- `htmlrocket build`
- `htmlrocket serve`

<div class="step-strip">
  <div class="step-card">
    <strong><code>--setup</code></strong>
    Make the folders and starter files if they are missing.
  </div>
  <div class="step-card">
    <strong><code>--once</code></strong>
    Build one time and exit.
  </div>
  <div class="step-card">
    <strong><code>--help</code></strong>
    Print help text and stop.
  </div>
  <div class="step-card">
    <strong><code>--host</code> / <code>--port</code></strong>
    Change where the built-in server listens.
  </div>
</div>

## The Three Commands Most People Need

```sh
htmlrocket --setup
htmlrocket
htmlrocket build
```

<div class="cheer-grid">
  <div class="cheer-card">
    <strong>Starting a new site</strong><br>
    Use <code>htmlrocket --setup</code> in an empty folder.
  </div>
  <div class="cheer-card">
    <strong>Working on your site</strong><br>
    Use <code>htmlrocket</code> to build, watch, and serve.
  </div>
  <div class="cheer-card">
    <strong>One quick build</strong><br>
    Use <code>htmlrocket build</code> or <code>htmlrocket --once</code>.
  </div>
</div>

## Commands

### `htmlrocket`

Builds the site, watches `src/` and `parts/`, serves `final/`, and enables
live reload by default.

CSS changes can swap in place. HTML, Markdown, JS, and parts changes reload
the page after a successful rebuild.

### `htmlrocket build`

Builds once and exits.

This is equivalent to `htmlrocket --once`.

### `htmlrocket serve`

Serves the existing `final/` directory without rebuilding it.

## Every Switch

### `--setup`

Creates the usual folders if they are missing:

- `src/`
- `parts/`
- `final/`
- `htmlrocket/`

It also writes a starter `README.md` and `.gitignore` if those files do not exist yet.

### `--once`

Builds the site one time and exits without starting the watcher or server.

That is handy for:

- quick checks
- CI jobs
- scripts
- people who do not want a watcher running in the terminal

### `--help`

Prints the built-in README and a short usage summary.

### `--host`

Changes the built-in server bind address.

Default:

```sh
0.0.0.0
```

### `--port`

Changes the built-in server port.

Default:

```sh
8080
```

### `--no-live-reload`

Disables the injected dev-only browser reloader in served HTML.

## You Can Combine Switches

This is a nice first command in a brand-new folder:

```sh
htmlrocket --setup --once
```

That creates the folders, builds the site one time, and exits.

If you want a different local port:

```sh
htmlrocket --port 3000
```
