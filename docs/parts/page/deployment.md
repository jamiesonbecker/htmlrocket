htmlRocket does not try to own deployment, but `post_build_command` makes it
easy to hook your preferred deployment step into the build loop.

## Basic Pattern

Put a command in `htmlrocket/config.yaml`:

```yaml
post_build_command: "rsync -a --delete final/ /var/www/example/"
```

That runs after every successful build.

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
