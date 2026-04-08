htmlRocket does not try to own deployment, but `post_build_command` makes it
easy to hook your preferred deployment step into the build loop.

<div class="journey-banner">
  <strong>Professional path:</strong> htmlRocket is perfectly usable as a serious static-site tool.
  Build into <code>final/</code>, publish that directory somewhere boring, and keep the source tree simple.
</div>

## Production Mindset

The basic production model is:

1. write source in `src/` and `parts/`
2. let htmlRocket build into `final/`
3. deploy `final/` with whatever static hosting path you trust

That could mean:

- syncing to a web root on the same machine
- pushing to S3-compatible storage
- using nginx or another static web server in front
- later using htmlRocket's own built-in server as that matures

<div class="pro-grid">
  <div class="pro-card">
    <strong>Good fit</strong>
    Docs sites, marketing sites, small company pages, personal sites, and content-heavy static pages.
  </div>
  <div class="pro-card">
    <strong>Keep it boring</strong>
    Production should usually mean a cheap, repeatable publish step, not clever runtime behavior.
  </div>
  <div class="pro-card">
    <strong>Static first</strong>
    Treat <code>final/</code> as the artifact you ship.
  </div>
</div>

## Basic Pattern

Put a command in `htmlrocket/config.yaml`:

```yaml
post_build_command: "rsync -a --delete final/ /var/www/example/"
```

That runs after every successful build.

## Common Production Shapes

### Local Web Root

Build locally and sync into a directory served by nginx, Apache, or another static server.

### Object Storage

Build locally and sync to S3-compatible storage or a CDN-backed bucket.

### CI Build Artifact

Run `htmlrocket --once` in CI, then publish `final/` as the artifact to deploy.

## Typical Uses

- sync to a local web root
- upload to S3-compatible storage
- invalidate a CDN
- push generated docs somewhere else on the same machine

## Example Commands

Local sync:

```yaml
post_build_command: "rsync -a --delete final/ /var/www/example/"
```

S3 sync:

```yaml
post_build_command: "aws s3 sync final/ s3://my-bucket --delete"
```

S3 plus CloudFront invalidation:

```yaml
post_build_command: "aws s3 sync final/ s3://my-bucket --delete && aws cloudfront create-invalidation --distribution-id ABC123 --paths '/*'"
```

## Caveats

The command runs after every rebuild, including while the watcher is active.

That means:

- keep it fast if you are editing frequently
- make it idempotent
- avoid commands that leave partial state behind

> The best `post_build_command` is boring, repeatable, and cheap.

## When Not To Use It

If your deployment step is slow, expensive, or production-sensitive, it may be
better to keep local rebuilds and publish steps separate.

## Related Pages

- [Why Pros Use htmlRocket]({{base_url}}why-pros/)
- [Example Site]({{base_url}}example-site/)
- [Configuration]({{base_url}}configuration/)
- [Command Line]({{base_url}}command-line/)
