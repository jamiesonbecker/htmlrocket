htmlRocket only has a few switches, which is part of the point.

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
</div>

## The Three Commands Most People Need

```sh
htmlrocket --setup
htmlrocket
htmlrocket --once
```

<div class="cheer-grid">
  <div class="cheer-card">
    <strong>Starting a new site</strong><br>
    Use <code>htmlrocket --setup</code> in an empty folder.
  </div>
  <div class="cheer-card">
    <strong>Working on your site</strong><br>
    Use <code>htmlrocket</code> to build and keep watching for changes.
  </div>
  <div class="cheer-card">
    <strong>One quick build</strong><br>
    Use <code>htmlrocket --once</code> if you do not want the watcher.
  </div>
</div>

## Every Switch

### `--setup`

Creates the usual folders if they are missing:

- `src/`
- `parts/`
- `final/`
- `htmlrocket/`

It also writes a starter `README.md` and `.gitignore` if those files do not exist yet.

### `--once`

Builds the site one time and exits.

That is handy for:

- quick checks
- CI jobs
- scripts
- people who do not want a watcher running in the terminal

### `--help`

Prints the built-in README and a short usage summary.

## You Can Combine Switches

This is a nice first command in a brand-new folder:

```sh
htmlrocket --setup --once
```

That creates the folders, builds the site one time, and exits.
