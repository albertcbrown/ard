---
role: engineer
status: done
attempt: 1
---
Bumps the direct dependency doublestar/v4 from v4.10.7 to v4.10.9 (patch release, no API change).

## Changes
- go.mod, go.sum: doublestar/v4 pinned to v4.10.9; hashes written by the go tool via `go get` and `go mod tidy`.

## Testing
Ran `make lint test`; all pass, no failures. No new tests needed. `git diff --stat` shows only go.mod and go.sum changed.

## Open issues
None.
