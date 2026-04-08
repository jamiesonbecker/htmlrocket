# htmlRocket

htmlRocket is a static site generator written in Go. It is designed to be fast, easy to use, and flexible. htmlRocket provides a simple way to generate static websites from a collection of markdown files.


## Getting Started

To use htmlRocket, you need to have Go installed on your system. If you don't have it already, you can download it from the official website.

The program looks for files with the extension '.md' in the src directory, and replaces the placeholders in the files with the corresponding values from the front matter and parts. (It also converts markdown to html.)

The program also looks for files with the extension '.html' in the parts directory, and replaces the placeholders in the src with the corresponding component content.

The program runs concurrently by using goroutines and WaitGroup.

The program also removes old files from the final directory if they are not in the finalFilenames slice.

To install htmlRocket, run the following command:


```sh
make install
```

This will build the htmlrocket binary and move it to /usr/local/bin/. You should now be able to run htmlRocket from the command line.

To generate your site, create a directory with your markdown files and run the following command:

```sh
htmlrocket --setup
```

This will set up your directories and wait for changes to those files.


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

Each HTML or Markdown file can contain "front matter", which is key-value pairs at the top of the file, with three dashes between it and the rest of the file. For example:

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

The front matter is parsed as YAML, and the values are available to the template as variables. The above example would be rendered as:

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

It's important to realize that parts are rendered RECURSIVELY. That means that
parts can always contain other parts, and in fact the recursion can be
infinite, because htmlRocket will loop until all parts are rendered and stop
when completed. This is useful for things like navigation bars, which can
contain other parts, which can contain other parts, etc.

This makes htmlRocket very powerful, and because all parts are read into
memory, very, very fast. Even large production websites should be rebuilt in
less than a second.

When you compare htmlRocket to other static site generators, you will find
that htmlRocket is much simpler, much faster, and much more powerful, but it
does not have as many features. For example, htmlRocket does not have a
built-in web server yet, but you can use any web server you want, and
htmlRocket will automatically rebuild your site when any of the source files
change, and automatically upload the changes to your web server, S3, or CDN.

For example, you could use ` + "`aws s3 sync`" + ` to upload your site to S3,
and then use ` + "`aws cloudfront create-invalidation`" + ` to invalidate the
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
must be a single line, but you can use ` + "`&&`" + ` to run multiple commands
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
    replaced as well (and so on to infinity).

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
