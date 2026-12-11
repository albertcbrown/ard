---
role: engineer
status: done
attempt: 1
---
The dashboard Issues box now lists only open issues that carry an `ard:` label, and idle rows show their furthest-along stage label (or `idle`) instead of `done`. Reader calls that see an issue closed now drop it from the cache.

## Changes
- `internal/ui/dashboard.go`: `hasArdLabel` and `idleReason` helpers, a new `kIdle` kind with a `-` mark, `dashRows` skips unlabelled issues; `+` is used only when the stage label's state is done. Title count, selection and Selected box follow `dashRows`.
- `internal/servecmd/snapshot.go`: `cachingReader` gains `GetIssue` and `ListIssues`; all three reads share a `cacheIssues` helper (closed removed, open refreshed with only `ard:` labels).
- Tests: new `TestDashRows`, updated `TestDashboardMarks`, fixtures given labels plus one unlabelled issue (#601), a `cachingReader` Get/List test, and the hold test's view 1 case given a label.
- Goldens regenerated with `-update` (dashboard and run-now goldens).
- `docs/proposal.md`: view 1 bullet describes the filter, idle reasons and marks.

## Testing
`go test ./...` passes, `go vet ./...` is clean and gofmt reports nothing on changed files. `TestHoldKeyPrompts` first failed because its view 1 issue had no label and was now filtered; I gave it one.

## Open issues
- The idle reason follows the stage-label proposal and the `-` idle mark is new; the owner has not confirmed either.
- I ran `go vet`, gofmt and the tests directly, not `make lint test` itself.
