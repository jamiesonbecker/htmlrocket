This page gives you starter files you can copy into a new htmlRocket site.

The goal is simple:

- bright and friendly
- easy to edit
- nice enough to show your family
- good for artwork, photos, and little projects

<div class="journey-banner">
  <strong>Good beginner order:</strong>
  <a href="{{base_url}}install/">Install</a> →
  <a href="{{base_url}}starter-site/">copy these files</a> →
  <a href="{{base_url}}getting-started/">learn the folders</a>
</div>

<div class="rainbow-band">
  <div class="rainbow-card">
    <strong>Easy win</strong>
    You can copy these files first and understand every detail later.
  </div>
  <div class="rainbow-card">
    <strong>Looks nice fast</strong>
    The CSS is cheerful but still clean enough for a real personal site.
  </div>
  <div class="rainbow-card">
    <strong>Good for art</strong>
    The gallery cards keep images responsive and tidy.
  </div>
</div>

## What You Will Have In The End

<div class="cheer-grid">
  <div class="cheer-card">
    <strong>A home page</strong><br>
    With a title, a short welcome message, and your own favorite things.
  </div>
  <div class="cheer-card">
    <strong>A header and footer</strong><br>
    So your site already feels like a real multi-page website.
  </div>
  <div class="cheer-card">
    <strong>An art gallery</strong><br>
    With image cards that resize nicely and look tidy on small screens.
  </div>
</div>

<div class="browser-demo">
  <div class="browser-demo-bar">
    <div class="browser-demo-dot"></div>
    <div class="browser-demo-url">http://127.0.0.1:8080/</div>
  </div>
  <div class="browser-demo-body">
    <div class="browser-demo-page">
      <span class="browser-demo-chip">your first site</span>
      <h3>My Art Club</h3>
      <p>Welcome to my website. I can share drawings, tell stories, and keep adding new pages.</p>
      <div class="demo-gallery">
        <div class="demo-art demo-art-1">Rainbow Cat</div>
        <div class="demo-art demo-art-2">Space Castle</div>
        <div class="demo-art demo-art-3">Rock Collection</div>
      </div>
    </div>
  </div>
</div>

## The Idea

<div class="kid-diagram">
  <div class="kid-box">
    <div class="kid-label">1. Copy the files</div>
    <code>src/ + parts/</code>
  </div>
  <div class="kid-arrow">→</div>
  <div class="kid-box">
    <div class="kid-label">2. Add your words and pictures</div>
    <code>art/, text, links</code>
  </div>
  <div class="kid-arrow">→</div>
  <div class="kid-box">
    <div class="kid-label">3. Build and share</div>
    <code>final/</code>
  </div>
</div>

## How It Comes Together

<div class="build-steps">
  <div class="build-step">
    <strong>Step 1</strong>
    Copy the starter page, starter CSS, header, and footer.
  </div>
  <div class="build-step">
    <strong>Step 2</strong>
    Change the title, list items, and image names to match your own site.
  </div>
  <div class="build-step">
    <strong>Step 3</strong>
    Put your own images in <code>src/art/</code> and refresh the page.
  </div>
</div>

## Step 1: Make These Files

<div class="step-strip">
  <div class="step-card">
    <strong>Page</strong>
    Put your main page in <code>src/index.html</code>.
  </div>
  <div class="step-card">
    <strong>Style</strong>
    Put the cheerful CSS in <code>src/style.css</code>.
  </div>
  <div class="step-card">
    <strong>Pieces</strong>
    Put header and footer parts in <code>parts/</code>.
  </div>
</div>

```text
src/index.html
src/style.css
parts/header.html
parts/footer.html
```

## Step 2: Use This Page

Save this as `src/index.html`:

```html
---
title: My Art Club
description: Drawings, ideas, and fun links.
---
<!DOCTYPE html>
<html>
<head>
  <title>{{title}}</title>
  <meta name="description" content="{{description}}">
  <link rel="stylesheet" href="/style.css">
</head>
<body>
  {{header}}

  <main class="page">
    <section class="hero">
      <p class="eyebrow">Made with htmlRocket</p>
      <h1>{{title}}</h1>
      <p class="lede">Welcome to my website. I can write stories, share drawings, and make new pages whenever I want.</p>
    </section>

    <section class="card">
      <h2>My Favorite Things</h2>
      <ul class="star-list">
        <li>Drawing dragons</li>
        <li>Building websites</li>
        <li>Collecting cool rocks</li>
      </ul>
    </section>

    <section class="card">
      <h2>My Artwork</h2>
      <div class="gallery">
        <figure class="art-card">
          <img src="/art/rainbow-cat.jpg" alt="Rainbow cat drawing">
          <figcaption>Rainbow Cat</figcaption>
        </figure>
        <figure class="art-card">
          <img src="/art/space-castle.jpg" alt="Space castle drawing">
          <figcaption>Space Castle</figcaption>
        </figure>
      </div>
    </section>
  </main>

  {{footer}}
</body>
</html>
```

## Step 3: Use These Parts

Save this as `parts/header.html`:

```html
<header class="site-header-box">
  <div>
    <p class="tiny-tag">hello internet</p>
    <h1 class="site-title-big">{{title}}</h1>
  </div>
  <nav class="site-nav">
    <a href="/">Home</a>
    <a href="/about/">About</a>
  </nav>
</header>
```

Save this as `parts/footer.html`:

```html
<footer class="site-footer-box">
  Built with htmlRocket and a big imagination.
</footer>
```

## Step 4: Use This Starter CSS

You can download the file directly:

- [kid-style.css]({{base_url}}starter-files/kid-style.css)

Or copy this into `src/style.css`:

```css
body {
  margin: 0;
  font-family: "Trebuchet MS", "Verdana", sans-serif;
  color: #17324a;
  background:
    radial-gradient(circle at top left, rgba(255, 148, 99, 0.25), transparent 28%),
    radial-gradient(circle at top right, rgba(84, 151, 255, 0.22), transparent 26%),
    linear-gradient(180deg, #fffdf6 0%, #fff4d8 100%);
}

img {
  max-width: 100%;
  height: auto;
  display: block;
}

.page {
  max-width: 920px;
  margin: 0 auto;
  padding: 24px 18px 48px;
}

.site-header-box,
.site-footer-box,
.card {
  margin: 18px auto;
  max-width: 920px;
  padding: 18px;
  border-radius: 20px;
  background: rgba(255, 255, 255, 0.86);
  border: 1px solid rgba(45, 82, 122, 0.12);
  box-shadow: 0 16px 34px rgba(94, 76, 38, 0.12);
}

.site-header-box {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  align-items: center;
}

.site-title-big,
.hero h1 {
  margin: 0;
}

.tiny-tag {
  margin: 0 0 8px;
  text-transform: uppercase;
  letter-spacing: 0.12em;
  color: #e46f2d;
  font-size: 0.78rem;
}

.site-nav {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}

.site-nav a {
  text-decoration: none;
  color: #0d6e79;
  font-weight: bold;
}

.hero {
  padding: 12px 0 6px;
}

.lede {
  font-size: 1.1rem;
}

.star-list li + li {
  margin-top: 8px;
}

.gallery {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 16px;
}

.art-card {
  margin: 0;
  overflow: hidden;
  border-radius: 18px;
  background: #fff;
  transition: transform 160ms ease, box-shadow 160ms ease;
}

.art-card img {
  width: 100%;
  aspect-ratio: 4 / 3;
  object-fit: cover;
}

.art-card:hover {
  transform: translateY(-4px) scale(1.01);
  box-shadow: 0 18px 30px rgba(37, 78, 123, 0.18);
}

.art-card figcaption {
  padding: 12px 14px 14px;
  font-weight: bold;
}
```

## Why The Art Gallery Works Well

The art images stay the right shape because the CSS uses:

- `width: 100%`
- `height: auto`
- `object-fit: cover` for the gallery cards

That makes the pictures fill the card neatly without getting squished.

## Want To Preview It Quickly?

If you just want a one-time build, use:

```sh
htmlrocket --setup --once
```

If you want htmlRocket to keep rebuilding while you edit files, use:

```sh
htmlrocket --setup
```

If you want to view the built files with Python 3 on Debian, Ubuntu, or Devuan:

```sh
cd final
python3 -m http.server 8000
```

Then open `http://127.0.0.1:8000/`.

<div class="cta-ribbon">
  When you are done copying these files, go to
  <a href="{{base_url}}getting-started/">Getting Started</a>
  to learn what each folder does.
</div>

## Tiny First Edits

- change `My Art Club` to your site name
- change the favorite-things list
- change the image filenames to match your own pictures
- add a new card with a story or a link page

## Then Make It Yours

1. change the title and description
2. add your own drawings or photos in `src/art/`
3. change the colors in `src/style.css`
4. add an `about.html` page when you feel ready
