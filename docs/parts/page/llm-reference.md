This page is a compact reference for automated readers and tools.

## Core Shape

- source pages live in `src/`
- reusable parts live in `parts/`
- built output goes to `final/`
- config lives in `htmlrocket/config.yaml`

## Main Commands

```sh
htmlrocket --setup
htmlrocket
htmlrocket dev
htmlrocket build
htmlrocket serve
htmlrocket --once
htmlrocket --setup --once
htmlrocket --help
```

## Command Switches

- `--setup`: create expected folders and starter files if missing
- `--once`: build once and exit without watcher or server
- `--host`: set bind address for the built-in server
- `--port`: set port for the built-in server
- `--no-live-reload`: disable dev-only browser reload injection
- `--help`: print built-in help text

## Output Rules

- `src/index.html` -> `final/index.html`
- `src/about.html` -> `final/about/index.html` by default
- `src/getting-started.md` -> `final/getting-started/index.html` by default
- `src/blog/README.md` -> `final/blog/index.html`
- if `never_convert_index_to_subdirs: true`, html files stay flat instead

## Processing Rules

- Markdown files in `src/` are converted to HTML before placeholder replacement
- Markdown files in `parts/` are converted to HTML before part substitution
- parts are expanded by repeated in-memory substitution until content stops changing
- page front matter replacements happen after parts
- global front matter replacements happen last

## Front Matter

- lightweight custom key/value parser, not full YAML semantics
- intended for short single-line values like `title` and `description`
- front matter block is delimited by `---`

## Config Fields

- `global_front_matter`
- `never_convert_index_to_subdirs`
- `post_build_command`
- `max_process_file_size`
- `processed_extensions`
- `trim_trailing_whitespace`

## Watcher Behavior

- normal `htmlrocket` / `htmlrocket dev` builds once, starts the server, and then watches `src/` and `parts/`
- rebuilds the whole site on relevant file changes
- whole-site rebuilds are intentional design, not an accidental limitation

## Built-In Server Behavior

- serves from `final/`
- resolves clean URLs like `/about/` to `final/about/index.html`
- does not expose directory listings
- injects a live-reload script only in dev-mode HTML responses, not into files on disk
- swaps linked local CSS in place when possible, otherwise reloads the page

## Recommended Human Pages

- beginners: `/`
- copy-paste starter files: `/starter-site/`
- install help: `/install/`
- folder model and linking: `/getting-started/`
- command switches: `/command-line/`
- HTML primer: `/html-basics/`
