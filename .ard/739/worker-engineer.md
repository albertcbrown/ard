---
role: engineer
status: done
attempt: 1
---
Filters the dashboard Issues box to open issues carrying an `ard:` label, replaces the false "done" on idle rows with the furthest stage label (or `idle`), and makes the cached reader refresh or drop issues on `GetIssue` and `ListIssues`.

## Changes
- internal/ui/dashboard.go: `hasArdLabel`, `idleReason`, new `kIdle` mark (`-`), filtered `dashRows`.
- internal/servecmd/snapshot.go: `cachingReader` gains `GetIssue` and `ListIssues`, sharing a `cacheIssues` helper with `SearchIssues`.
- Tests and regenerated goldens for the dashboard and the cache.
- docs/proposal.md: view 1 text updated for the filter and the `-`/`+` marks.

## Testing
After resolving the merge, `go build ./...` and `go test ./internal/ui ./internal/servecmd` pass.

## Conflicts
- docs/proposal.md: kept this branch's updated view 1 bullet and main's new view 2 (Issues) bullet.

## Open issues
None.
