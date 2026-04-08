If you are brand new to HTML, start small.

## A Tiny HTML Page

```html
<!DOCTYPE html>
<html>
<head>
  <title>My First Page</title>
</head>
<body>
  <h1>Hello!</h1>
  <p>This is my first web page.</p>
</body>
</html>
```

That gives you:

- a page title
- a big heading
- one paragraph

## Three Tags You Will Use Right Away

### `<h1>`

Big main heading.

### `<p>`

Paragraph text.

### `<a>`

A link:

```html
<a href="https://example.com">Click me</a>
```

## Learn More

- [W3Schools HTML Tutorial](https://www.w3schools.com/html/)
- [W3Schools CSS Tutorial](https://www.w3schools.com/css/)
- [Python `http.server` docs](https://docs.python.org/3/library/http.server.html)

## View Your Site Locally

On modern Debian-based systems like Devuan and Ubuntu, use Python 3 explicitly:

```sh
python3 -m http.server 8000
```

Then open:

```text
http://127.0.0.1:8000/
```

If you want to serve the built site, run that command inside your `final/`
directory.

> This uses Python 3's built-in `http.server` module. The official Python docs
> describe the command as `python -m http.server [OPTIONS] [port]`, but on
> many systems `python3` is the clearest choice for beginners.
