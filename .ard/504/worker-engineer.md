---
role: engineer
status: done
attempt: 1
---
Adds Go doc comments to the three undocumented exported declarations in internal/executor, so the docs scanner findings clear. Comments only; no behaviour change. The branch already held this work, so I made no new edits.

## Changes
- internal/executor/executor.go: doc comment on `Job`, and a comment on the `Combined`/`Stdout` const block describing the log stream each selects (checked against `Handle.LogPath` and `Handle.StdoutPath`).
- internal/executor/errors.go: comment on the sentinel error var block starting with `ErrInvalidJob`; the existing per-name comments are unchanged.

## Testing
Ran `go build`, `go vet` and `gofmt -l` on internal/executor; all clean. No tests added, since only comments changed. I did not rerun `make lint test` in this round.

## Open issues
None.
