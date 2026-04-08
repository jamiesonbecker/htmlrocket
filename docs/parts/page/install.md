There are three easy ways to install htmlRocket.

<div class="journey-banner">
  <strong>New here?</strong> Install htmlRocket, then go straight to
  <a href="{{base_url}}starter-site/">Starter Site</a>
  for copy-paste beginner files.
</div>

<div class="step-strip">
  <div class="step-card">
    <strong>Fastest</strong>
    Download the ready-made Linux binary.
  </div>
  <div class="step-card">
    <strong>If you have Go</strong>
    Build it yourself in one command.
  </div>
  <div class="step-card">
    <strong>If you like Go tools</strong>
    Use <code>go install</code>.
  </div>
</div>

## Easiest For Linux

If you are on Linux `x86_64`, use the prebuilt binary:

```sh
curl -fsSL http://htmlrocket.z/downloads/htmlrocket-linux-amd64 -o /tmp/htmlrocket && \
chmod +x /tmp/htmlrocket && \
sudo install /tmp/htmlrocket /usr/local/bin/htmlrocket
```

Then check:

```sh
htmlrocket --help
```

<div class="friendly-note">
  If you are new to the command line, <code>/usr/local/bin</code> is the normal place for tools you install yourself.
</div>

## If You Already Have Go

You can build it yourself:

```sh
go build
sudo install ./htmlrocket /usr/local/bin/htmlrocket
```

## If You Like `go install`

You can also use:

```sh
go install htmlrocket
```

That is nice if you already use Go every day.

## If The Command Is Not Found

Most systems already use `/usr/local/bin`, but not all of them do.

Check:

```sh
command -v htmlrocket
```

If nothing prints:

1. open a new terminal window
2. try again
3. if it still fails, your `PATH` may not include `/usr/local/bin`

In that case, add `/usr/local/bin` to your `PATH` or install htmlRocket
somewhere that already is in your `PATH`.

> `/usr/local/bin` is the normal place for local tools. Avoid `/usr/bin` unless
> you have a specific reason.

<div class="cta-ribbon">
  Installed and ready? Next stop:
  <a href="{{base_url}}starter-site/">Starter Site</a>.
</div>
