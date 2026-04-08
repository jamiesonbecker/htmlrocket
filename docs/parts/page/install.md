There are three practical ways to install htmlRocket.

## 1. Build It Yourself

If you already have Go:

```sh
go build
sudo install ./htmlrocket /usr/local/bin/htmlrocket
```

## 2. Install With Go

If you want Go to build and install it in one step:

```sh
go install htmlrocket
```

That is convenient if your Go environment is already set up the way you like.

## 3. Download The Precompiled Linux Binary

For Linux `x86_64`, the docs site hosts a prebuilt binary here:

```text
http://htmlrocket.z/downloads/htmlrocket-linux-amd64
```

One-line install:

```sh
curl -fsSL http://htmlrocket.z/downloads/htmlrocket-linux-amd64 -o /tmp/htmlrocket && \
chmod +x /tmp/htmlrocket && \
sudo install /tmp/htmlrocket /usr/local/bin/htmlrocket
```

## PATH Note

`/usr/local/bin` is usually already in your `PATH`, but not always.

After installing, check:

```sh
command -v htmlrocket
```

If that prints nothing, open a new shell first. If it still is not found, your
shell environment may not include `/usr/local/bin`.

In that case, either:

- add `/usr/local/bin` to your `PATH`
- or install to a directory that is already on your `PATH`

> For normal local installs, `/usr/local/bin` is the right default. Avoid
> `/usr/bin` unless you have a specific reason.
