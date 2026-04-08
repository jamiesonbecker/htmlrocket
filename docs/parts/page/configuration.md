The config file lives at:

```text
htmlrocket/config.yaml
```

You do not need to change much at first.

<div class="friendly-note">
  Many sites can leave this file almost alone. The defaults are meant to be useful.
</div>

## A Small Example

```yaml
global_front_matter:
  base_url: /

never_convert_index_to_subdirs: false
post_build_command: ""
max_process_file_size: 50000
processed_extensions:
  - html
  - md
  - css
```

## The Settings Most People Care About

<div class="cheer-grid">
  <div class="cheer-card">
    <strong>Most common</strong><br>
    Set <code>base_url</code> and maybe a <code>post_build_command</code>.
  </div>
  <div class="cheer-card">
    <strong>Less common</strong><br>
    Change clean URL behavior or processed file types.
  </div>
</div>

### `global_front_matter`

These are values you can use everywhere, such as `{{base_url}}`.

### `never_convert_index_to_subdirs`

This turns off clean URLs.

If it is `false`, `about.html` becomes:

<div class="path-example">
  <div class="path-row">
    <code>src/about.html</code>
    <span class="arrow">→</span>
    <code>final/about/index.html</code>
  </div>
</div>

If it is `true`, it stays:

<div class="path-example">
  <div class="path-row">
    <code>src/about.html</code>
    <span class="arrow">→</span>
    <code>final/about.html</code>
  </div>
</div>

### `post_build_command`

Run something after every build.

Examples:

- copy files somewhere else
- upload to a server
- clear a CDN cache

### `processed_extensions`

These are the file types htmlRocket looks inside.

If a file type is not listed here, htmlRocket usually just copies it through.

### `max_process_file_size`

Very large files are copied instead of scanned for placeholders.

That helps performance.
