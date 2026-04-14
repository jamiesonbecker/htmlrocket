# htmlRocket

htmlRocket is a fast static-site generator for people who want to write normal
HTML, sprinkle in Markdown where it helps, reuse partials, and get clean output
without adopting a heavy framework.

It is intentionally static-first and local-first. The goal is to make building,
watching, serving, and publishing static sites pleasant without turning the
tool into a whole distributed application platform.

You put pages in `src/`, reusable pieces in `parts/`, and htmlRocket builds the
site into `final/`.

For the upcoming module split/refactor, see [Refactor Handoff](./REFACTOR_HANDOFF.md).


## Getting Started

To use htmlRocket, you need Go installed.

The basic idea is simple:

- put pages in `src/`
- put reusable pieces in `parts/`
- htmlRocket builds the finished site into `final/`

Markdown files are converted to HTML. Normal files like CSS, images, and
downloads are copied through.

To install htmlRocket, run the following command:


```sh
make install
```

This will build the htmlrocket binary and move it to /usr/local/bin/. You should now be able to run htmlRocket from the command line.

To create a site in an empty directory, run:

```sh
htmlrocket --setup
```

This creates the expected folders, builds the site, starts watching for
changes, and serves `final/` on `http://localhost:8080/`.

If you want to build once and exit without watching, use:

```sh
htmlrocket --once
```

You can combine them:

```sh
htmlrocket --setup --once
```

## Command Line Switches

- `--setup` creates the expected folders and starter files if they do not exist
- `--once` builds the site one time and exits without starting the watcher or server
- `--host` changes the bind address for the built-in server
- `--port` changes the built-in server port
- `--no-live-reload` disables browser reload injection in dev mode
- `--help` prints the embedded README and usage help

## Commands

- `htmlrocket` or `htmlrocket dev` builds, watches, and serves locally
- `htmlrocket build` builds once and exits
- `htmlrocket serve` serves the existing `final/` directory

In dev mode, htmlRocket injects a browser helper only into served HTML
responses. CSS edits can update in place; page, Markdown, JS, and parts changes
trigger a page reload after a successful rebuild.


## Contributing
If you find a bug or have a feature request, please create an issue on GitHub.

Pull requests are welcome! To get started, clone the repository and run the following command to build the htmlRocket binary:

```sh
make build
```


## Setup

If invoked with the `--setup` switch, htmlRocket will create the following directories:

 * src/ - where you will place all of your sources, including Markdown, HTML, binary images, JS, CSS, etc.
 * parts/ - where you will place all of your partials, which are all HTML files
 * final/ - where the final HTML files will be written
 * htmlrocket/ - where the configuration file will be written (including what commands to run after the site is built)

htmlRocket will also create `.gitignore` and `README.md` files if they do not exist.

htmlRocket will not overwrite existing files, except in the final/ directory, which is always overwritten.

In a normal site repository, you will usually want `final/` in `.gitignore`.
It is generated output, not source. htmlRocket will create a starter
`.gitignore` with `final/` ignored if one does not already exist.

By default, htmlRocket also rewrites page-style outputs into directory-style
URLs. For example:

```text
src/getting-started.md     -> final/getting-started/index.html
src/about.html             -> final/about/index.html
src/blog/README.md         -> final/blog/index.html
```

That means your internal links should usually target clean paths like
`/getting-started/` instead of `/getting-started.html`. If you prefer flat
filenames, set `never_convert_index_to_subdirs: true`.

Each HTML or Markdown file can contain simple front matter, which is a block of
top-of-file key-value pairs separated from the rest of the file by `---`. For
example:

```yaml
---
title: My Page
date: 2024-01-01
---
<!DOCTYPE html>
<html>
<title>{{title}}</title>
Created on {{date}}
</html>
```

htmlRocket parses this as a lightweight key-value header and makes those values
available to the template as variables. The above example would be rendered as:

```html
<!DOCTYPE html>
<html>
<title>My Page</title>
Created on 2024-01-01
</html>
```

Every file in parts/ is also parsed and made available to the template as variables. For example, if you have a file named parts/header.html with the following contents:

```html
<header>
<h1>{{title}}</h1>
</header>
```

Then you can include it in your HTML files like this:

```yaml
title: My Page
---
<!DOCTYPE html>
<html>
{{header}}
</html>
```

The above example would be rendered as:

```html
<!DOCTYPE html>
<html>
<header>
<h1>My Page</h1>
</header>
</html>
```

It's important to realize that parts are resolved by repeated in-memory
substitution until the content stops changing. This is not recursion in the
usual "runaway call stack" sense. htmlRocket keeps rewriting the current page
content until every available part replacement has settled into a final result.

That means parts can contain other parts arbitrarily deeply, and htmlRocket
will keep expanding them until the page reaches a fixed point. Because the
engine is operating on a finite set of already-loaded strings in memory, this
process is bounded and remains extremely fast. This is useful for things like
navigation bars, layouts, wrappers, and other deep composition patterns.

This makes htmlRocket very powerful, and because all parts are read into
memory, very, very fast. Even large production websites should be rebuilt in
less than a second.

When you compare htmlRocket to other static site generators, you will find
that htmlRocket is much simpler, much faster, and much more powerful, but it
does not have as many features. For example, htmlRocket does not have a
built-in web server yet, but you can use any web server you want, and
htmlRocket will automatically rebuild your site when any of the source files
change, and automatically upload the changes to your web server, S3, or CDN.

For example, you could use `aws s3 sync` to upload your site to S3,
and then use `aws cloudfront create-invalidation` to invalidate the
CloudFront cache.


## Configuration

htmlRocket can be configured using a config.yaml file in the htmlrocket/
subdirectory. Here is an example configuration file.

```yaml
global_front_matter:
    # examples of what you might replace in your pages
    base_url: https://example.com/
    pretitle: My Awesome Site
    description: This is my awesome site.

# used for htmlrocket itself:
never_convert_index_to_subdirs: false
post_build_command: ""

# recommended to keep this at 50kb
max_process_file_size: 50000

# you could add .css or .js to the below
processed_extensions:
    - html
    - md
```

Configuration is intentionally read from a fixed location. htmlRocket expects a
site to use `src/`, `parts/`, `final/`, and `htmlrocket/config.yaml`. That
keeps setup explicit, keeps the implementation small, and avoids spending speed
and complexity on path indirection.

### global_front_matter

A list of key-value pairs that will be available globally for things like {{base_url}}.

### never_convert_index_to_subdirs

If set to true, htmlRocket will not automatically generate subdirectories for your html
files. (Normally, a file named `profile.html` would be renamed to `profile/index.html`
in the `final/` build directory).

### post_build_command

A command to run after your site has been generated.
This is useful for things like uploading the site
to S3, invalidating the CloudFront cache, etc. The command is run in a shell
with the current working directory set to the current directory. The command
must be a single line, but you can use `&&` to run multiple commands
on one line. For example, the following command will upload the site to S3 and
then invalidate the CloudFront cache:

```yaml
post_build_command:
	-- aws s3 sync final/ s3://my-bucket --delete &&
	-- aws cloudfront create-invalidation --distribution-id my-distribution-id --paths "/*"
```

### max_process_file_size

`max_process_file_size` is a 64-bit integer that contains
the maximum number of bytes that a file will be scanned for tags. If you don't
set it, it defaults to 50KB. (Larger files probably don't contain our tags and
should just be copied rather than processed.)


### processed_extensions

processed_extensions is a list of extensions that will be searched for
tags. For performance, you should keep this short. (If you're not using
markdown, you could remove .md).


htmlRocket is designed to be the last static site generator you will ever
need!

The watcher intentionally rebuilds the entire site after each relevant file
change. Partial rebuilds are possible in theory, but in practice the full build
is fast enough that the simpler and more reliable whole-site rebuild wins.

## Roadmap

 *  optionally, track and list when parts haven't been used.
 *  built-in webserver
 *  automatic publishing to S3 and Git (Github, Gitea, Gitlab, etc)
 *  webhook for calling when changes are made to Git repo
 *  plugins?

## Tips

1.  Don't include .html or .md on the end of your replacement tags. Your tags
    should always look like `{{header}}` for `parts/header.html`, or
    `{{form.password-update-button}}` for a file named
    `parts/password-update-button.html`.

2.  Don't forget that Markdown files are converted to HTML before being used,
    whether they live in `parts/` or `src/`. That means that something like
    this can happen for `parts/page.md`:

    ```markdown
    {{html-page-begin}}

    # hello world

    {{html-page-end}}
    ```

    That means this would *first* be converted to something like this:
    ```html
    {{html-page-begin}}

    <h1>hello world</h1>

    {{html-page-end}}
    ```

    And, then, presuming there were files in `parts/` named
    `html-page-begin.html` and `html-page-end.html`, those tags would get
    replaced as well. htmlRocket keeps doing that until the rendered content
    stops changing.

3.  Don't forget that files in subdirectories under `parts/` will get
    replaced as `subdir1.subdir2.filename`.

4.  For performance, there are *IS NO RELATIVE* keynames! That means
    that if you have a part in a subdirectory that refers to another part
    in the same directory, that part must be an absolute keyname.
    Example: `parts/forms/signin.html` wants to include `password-field.html`,
    in the same directory, the keyname has to be `{{forms.password-field.html}}`.

5.  Although there's no performance impact, for your own sanity it's highly
    advisable to keep your directory structure fairly flat (probably no more
    than three levels deep even for complex sites).  It's perfectly ok to keep
    all the parts in a single directory.

## FAQ

**Q. Why is `parts/` a separate directory from `src/`?**

A. The contents of `parts/` are not copied verbatim to your final server.
If a file in parts isn't actually used in HTML files, it's just left aside.


## License

htmlRocket is released under the MIT License. See LICENSE for more information.
