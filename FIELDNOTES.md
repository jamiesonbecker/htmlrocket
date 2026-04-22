# Field Notes

## 2026-04-21 — Run 00001 — add repo-local ops state

- Scope:
  - establish committed repo-local operator state for `htmlrocket`
- Findings:
  - repo was clean on `master`
  - repo lacked committed `FIELDNOTES.md` and `loop.db`
  - `origin` was still configured as an HTTP URL and may need normalization if
    push fails
- Validation:
  - `env GOWORK=off GOPROXY=direct GOPRIVATE='forgejo.z/*' GOINSECURE='forgejo.z/*' go test ./...`
- Follow-up:
  - `1001` verify downstream consumer expectations for `htmlrocket`

## 2026-04-21 — Run 00002 — ignore local Codex scratch state

- Scope:
  - stop nested helper checkouts from reading as dirty solely because Codex
    created local scratch state
- Findings:
  - the only remaining dirt in `/data/infra-2026/htmlrocket` was an untracked
    `.codex/` directory
  - this is local tool scratch, not source material
- Change:
  - added `.codex` and `.codex/` to `.gitignore`

## 2026-04-21 — Run 00003 — remove checked-in vendoring

- Scope:
  - remove the tracked Go `vendor/` tree from the source repo and stop
    encouraging vendoring in scaffolded site `.gitignore` files
- Findings:
  - the repo still carried a checked-in Go `vendor/` tree
  - `cli.go` still suggested `vendor/` in scaffolded `.gitignore`
- Validation:
  - run standalone repo tests without vendored source after removal
