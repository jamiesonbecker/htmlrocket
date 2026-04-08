htmlRocket uses four folders. That is the whole project shape.

<div class="journey-banner">
  <strong>Already copied the beginner files?</strong> Good. This page explains
  what each folder is for and what htmlRocket builds for you.
</div>

<div class="rainbow-band">
  <div class="rainbow-card">
    <strong>`src/`</strong>
    The pages and files you make.
  </div>
  <div class="rainbow-card">
    <strong>`parts/`</strong>
    Reusable pieces like headers and footers.
  </div>
  <div class="rainbow-card">
    <strong>`final/`</strong>
    The finished site htmlRocket builds for you.
  </div>
  <div class="rainbow-card">
    <strong>`htmlrocket/`</strong>
    Config and helper files.
  </div>
</div>

- `src/` is where your pages live
- `parts/` is where reusable pieces live
- `final/` is the built website
- `htmlrocket/` is where config lives

<div class="step-strip">
  <div class="step-card">
    <strong>1. Write</strong>
    Make files in <code>src/</code>.
  </div>
  <div class="step-card">
    <strong>2. Reuse</strong>
    Put repeated pieces in <code>parts/</code>.
  </div>
  <div class="step-card">
    <strong>3. Build</strong>
    htmlRocket writes the finished site into <code>final/</code>.
  </div>
</div>

## Your First Run

In an empty folder, run:

```sh
htmlrocket --setup
```

That creates the folders if they do not exist and starts watching for changes.

If you only want one build and then want the program to stop, use:

```sh
htmlrocket --setup --once
```

## Your First Page

Make a file called `src/index.html`:

```html
<!DOCTYPE html>
<html>
<body>
  <h1>Hello!</h1>
  <p>This is my website.</p>
</body>
</html>
```

htmlRocket will build that into:

```text
final/index.html
```

<div class="friendly-note">
  Edit in <code>src/</code>. Look at the result in <code>final/</code>.
</div>

## What `final/` Is For

`final/` is built output. It is not where you normally edit your site.

> In most projects, `final/` should be in `.gitignore`.

## Running Again Later

After setup, you can usually just run:

```sh
htmlrocket
```

That rebuilds the site and watches for changes.

If you want one quick build without watching:

```sh
htmlrocket --once
```

## Linking To Other Pages

htmlRocket makes clean URLs by default.

<div class="path-example">
  <div class="path-row">
    <code>src/about.html</code>
    <span class="arrow">→</span>
    <code>final/about/index.html</code>
  </div>
  <div class="path-row">
    <code>src/getting-started.md</code>
    <span class="arrow">→</span>
    <code>final/getting-started/index.html</code>
  </div>
</div>

So your links should usually look like this:

```html
<a href="/about/">About</a>
```

not like this:

```html
<a href="/about.html">About</a>
```

## Images, CSS, And Other Files

Normal files like images, CSS, PDFs, and downloads can live in `src/`.
htmlRocket copies them into `final/`.

<div class="cheer-grid">
  <div class="cheer-card">
    <strong>Good first pages</strong><br>
    Try <code>src/index.html</code> and <code>src/about.html</code>.
  </div>
  <div class="cheer-card">
    <strong>Good first parts</strong><br>
    Try <code>parts/header.html</code> and <code>parts/footer.html</code>.
  </div>
</div>

<div class="cta-ribbon">
  Want a full beginner example instead of a blank page?
  <a href="{{base_url}}starter-site/">Open Starter Site</a>.
</div>
