The site config lives at `htmlrocket/config.yaml`.

Example:

```yaml
global_front_matter:
  base_url: /
  pretitle: My Site

never_convert_index_to_subdirs: false
post_build_command: ""
max_process_file_size: 50000
processed_extensions:
  - html
  - md
  - css
```

## Key Settings

### `global_front_matter`

Values that are available everywhere, such as `{{base_url}}`.

### `never_convert_index_to_subdirs`

Disables the clean-URL rewrite so `about.html` stays `about.html`.

### `post_build_command`

Runs after every build. This is useful for sync, deployment, cache invalidation,
or other local automation.

### `max_process_file_size`

Files larger than this are copied instead of scanned for tags. That avoids
wasting time on large assets that are unlikely to contain placeholders.

### `processed_extensions`

Only files with these extensions are scanned for placeholders and front matter.
Keeping this list short helps performance.

## Repository Hygiene

In most projects, `final/` belongs in `.gitignore`. Keep source in `src/` and
`parts/`, and treat `final/` as disposable build output.
