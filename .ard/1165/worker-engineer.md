---
role: engineer
status: done
attempt: 1
---
Adds a test that calls `Git.RmCached` by name, so the missing-tests finding for it is resolved.

## Changes
- `internal/gitx/rmcached_test.go` (new): `TestRmCached` with table cases for a tracked path (staged `D`, file kept on disk), an untracked path (ignored), a glob taken literally, and several paths in one call, plus an error case for a non-repository directory (`gitx: rm`).

## Testing
- `go test ./internal/gitx -run TestRmCached -count=1`: pass.
- `go vet ./internal/gitx` and `go test ./internal/gitx -count=1`: pass; gofmt reports nothing.

## Open issues
- `make lint test` timed out in this environment (2 minute limit), so I did not run the full suite or the linter. I ran only the package's vet and tests.
