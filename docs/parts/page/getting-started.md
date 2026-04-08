htmlRocket expects a site to use these directories:

- `src/` for pages and assets
- `parts/` for reusable partials
- `final/` for generated output
- `htmlrocket/` for config and generated metadata

## First Run

To turn a directory into an htmlRocket site explicitly, run:

```sh
htmlrocket --setup
```

That creates the expected directories if they are missing, writes a starter
config file if needed, and then starts the watch loop.

> In a normal site repository, `final/` should usually be in `.gitignore`. It
> is generated output, not source.

After that, running:

```sh
htmlrocket
```

will rebuild and watch the existing site.

## Linking Between Pages

By default, htmlRocket rewrites page-style sources into directory-style output:

```text
src/getting-started.md -> final/getting-started/index.html
src/about.html         -> final/about/index.html
src/blog/README.md     -> final/blog/index.html
```

So links should usually target the clean URL:

```html
<a href="{{base_url}}getting-started/">Getting Started</a>
```

and not:

```html
<a href="{{base_url}}getting-started.html">Getting Started</a>
```

If you want flat output filenames instead, set:

```yaml
never_convert_index_to_subdirs: true
```

> If you forget this rule, the failure mode is usually broken internal links,
> not a broken build.

## Static Assets

Files that are not processed as page content are copied through into `final/`.
That includes things like images, downloads, and stylesheets.
