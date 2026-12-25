---
role: engineer
status: done
attempt: 1
---
Documents how starter role upgrades reach the repository, the drift states, the lock, where drift is reported, and the command center notice and `U` key. Docs only.

## Changes
- `docs/site/operations.md`: rewrote Upgrades (PR flow, human merge, drift state table, severity, lock, `setup --check` / `config check` strings, `starter.drift` event).
- `docs/site/command-center.md`: expanded the Starter update bullet (notice, warnings, older binary, dialog, toasts, dry-run).
- `docs/site/keys.md`: paragraph on the dashboard-only `starter_update` key; table row unchanged.
- `docs/site/troubleshooting.md`: "ard-init branch already exists" and "binary older than ard-init.lock".
- `docs/site/getting-started.md`: link to the Upgrades section.

## Testing
`go test ./internal/docscheck/...` passes. It first failed because a code span beginning `ard binary` was read as a command; the toast text is now quoted instead. Quoted strings were checked against the code by grep.

## Open issues
- `make docs-check` could not run fully here: `mkdocs` is not installed, so the strict build (anchors) was not run.
