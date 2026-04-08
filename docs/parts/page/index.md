htmlRocket is a simple way to make a website if you already know a little HTML
or want to learn by building something real.

<div class="journey-banner">
  <strong>Best first click:</strong> if you want the easiest path, open
  <a href="{{base_url}}starter-site/">Starter Site</a> and copy the files.
</div>

<div class="path-split">
  <div class="path-card path-card-beginner">
    <h3>Start Here If You Are New</h3>
    <p>Learn the basics, copy the starter files, and get a cheerful first site online fast.</p>
    <a href="{{base_url}}starter-site/">Go to Starter Site →</a>
  </div>
  <div class="path-card path-card-pro">
    <h3>Start Here If You Already Know HTML</h3>
    <p>Jump straight to project structure, deployment, and production-minded usage without the kid-gloves walkthrough.</p>
    <a href="{{base_url}}why-pros/">Why Pros Use htmlRocket →</a><br>
    <a href="{{base_url}}deployment/">Go to Deployment →</a><br>
    <a href="{{base_url}}example-site/">See Example Site →</a><br>
    <a href="{{base_url}}configuration/">See Configuration →</a>
  </div>
</div>

## Two Ways To Use htmlRocket

<div class="pro-grid">
  <div class="pro-card">
    <strong>Beginner path</strong>
    Copy the starter site, change the words and pictures, and learn HTML by building.
  </div>
  <div class="pro-card">
    <strong>Professional path</strong>
    Use route shells, reusable parts, config, and a boring deployment step for a real static site workflow.
  </div>
  <div class="pro-card">
    <strong>Same tool, different depth</strong>
    The beginner path is not a toy mode. It is the same generator, just explained more gently.
  </div>
</div>

<div class="rainbow-band">
  <div class="rainbow-card">
    <strong>1. Install</strong>
    Get the <code>htmlrocket</code> command working.
  </div>
  <div class="rainbow-card">
    <strong>2. Copy</strong>
    Use the starter page and starter CSS.
  </div>
  <div class="rainbow-card">
    <strong>3. Change</strong>
    Put in your own words, colors, and art.
  </div>
  <div class="rainbow-card">
    <strong>4. Share</strong>
    Open the built page and show somebody.
  </div>
</div>

<div class="hero-burst">
  <div class="hero-card hero-card-primary">
    <strong>Write a page.</strong><br>
    Put your HTML in <code>src/</code>.
  </div>
  <div class="hero-card">
    <strong>Add reusable pieces.</strong><br>
    Put headers and footers in <code>parts/</code>.
  </div>
  <div class="hero-card">
    <strong>See the result fast.</strong><br>
    htmlRocket builds the website into <code>final/</code>.
  </div>
  <div class="hero-card hero-card-action">
    <strong>Want the easiest start?</strong><br>
    Use the colorful starter kit with copy-paste files.<br>
    <a href="{{base_url}}starter-site/">Go to Starter Site →</a>
  </div>
</div>

## The Big Idea

You do not need to learn a giant framework first.

- Write HTML in `src/`
- Reuse pieces from `parts/`
- Open the finished site from `final/`
- Edit, save, refresh, smile

## A Tiny Map

<div class="kid-diagram">
  <div class="kid-box">
    <div class="kid-label">1. You write</div>
    <code>src/index.html</code>
  </div>
  <div class="kid-arrow">→</div>
  <div class="kid-box">
    <div class="kid-label">2. htmlRocket builds</div>
    <code>final/index.html</code>
  </div>
  <div class="kid-arrow">→</div>
  <div class="kid-box">
    <div class="kid-label">3. Browser shows</div>
    <code>Your website</code>
  </div>
</div>

## Your First Three Steps

1. Install htmlRocket.
2. Run `htmlrocket --setup` in an empty folder.
3. Put a page in `src/` and open the built site.

<div class="journey-path">
  <div class="journey-step">
    <strong>First</strong>
    Install htmlRocket so the command works.
  </div>
  <div class="journey-step">
    <strong>Next</strong>
    Copy the starter page and starter CSS.
  </div>
  <div class="journey-step">
    <strong>Then</strong>
    Change the words, colors, and pictures to make it yours.
  </div>
  <div class="journey-step">
    <strong>After that</strong>
    Add more pages when you feel ready.
  </div>
</div>

## Your First 15 Minutes

1. Open [Install]({{base_url}}install/) and get the command working.
2. Open [Starter Site]({{base_url}}starter-site/) and copy the example files.
3. Change the title, the list, and the artwork names.
4. Run `htmlrocket --setup` and refresh the browser.

## What You Are Building

<div class="step-strip">
  <div class="step-card">
    <strong>A real homepage</strong>
    Not just a blank demo file.
  </div>
  <div class="step-card">
    <strong>A reusable layout</strong>
    Header and footer parts you can use on more pages later.
  </div>
  <div class="step-card">
    <strong>A colorful gallery</strong>
    A good first place to show artwork, projects, or photos.
  </div>
</div>

<div class="browser-demo">
  <div class="browser-demo-bar">
    <div class="browser-demo-dot"></div>
    <div class="browser-demo-url">http://127.0.0.1:8080/</div>
  </div>
  <div class="browser-demo-body">
    <div class="browser-demo-page">
      <span class="browser-demo-chip">made with htmlRocket</span>
      <h3>My Art Club</h3>
      <p>A bright little home page with a title, a welcome message, and a few pieces of art.</p>
      <div class="demo-gallery">
        <div class="demo-art demo-art-1">Rainbow Cat</div>
        <div class="demo-art demo-art-2">Space Castle</div>
        <div class="demo-art demo-art-3">Dragon Garden</div>
      </div>
    </div>
  </div>
</div>

## First Page Example

This is a perfectly fine first page:

```html
<!DOCTYPE html>
<html>
<head>
  <title>My First Website</title>
</head>
<body>
  <h1>Hello!</h1>
  <p>I made a website.</p>
</body>
</html>
```

Save that as `src/index.html`.

## Want A Header On Every Page?

If you put this in `parts/header.html`:

```html
<header>
  <h1>My Amazing Website</h1>
</header>
```

then you can use it in a page like this:

```html
<!DOCTYPE html>
<html>
<body>
  {{header}}
  <p>Welcome to my site.</p>
</body>
</html>
```

That `{{header}}` works like a simple include.

## If You Are New To HTML

Start with:

- [HTML Tutorial at W3Schools](https://www.w3schools.com/html/)
- [CSS Tutorial at W3Schools](https://www.w3schools.com/css/)

If you want a super-simple HTML page first, read [HTML Basics]({{base_url}}html-basics/).

## Next Steps

<div class="cta-ribbon">
  If you only click one page after this one, click
  <a href="{{base_url}}starter-site/">Starter Site</a>.
</div>

- Read [Getting Started]({{base_url}}getting-started/) for the directory layout
  in a little more detail.
- Read [Install]({{base_url}}install/) for `go build`, `go install`, and the
  hosted Linux binary.
- Read [Command Line]({{base_url}}command-line/) if you want the switches in
  one short page.
- Read [HTML Basics]({{base_url}}html-basics/) if you want a beginner-friendly
  page primer.
- Read [Starter Site]({{base_url}}starter-site/) if you want copy-paste files
  that already look nice.
- Read [Example Site]({{base_url}}example-site/) for a concrete project shape.
- Read [Parts And Layouts]({{base_url}}parts-and-layouts/) for composition.
