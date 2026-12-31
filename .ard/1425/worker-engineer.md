---
role: engineer
status: done
attempt: 1
---
Adds tests that call and exercise `ScopeOf`, `RenderScope` and `LinesOf` in the closeout package, which no test covered. No production code changed.

## Changes
- `internal/closeout/network_test.go`: `failCloseouts` (a source that returns an error) and `workerRecord` helpers. New `TestScopeOf`, `TestLinesOf` and `TestRenderScope`.

## Testing
Ran `go test ./internal/closeout/` and `make lint test`; all pass. The new tests cover source and decode errors, no result found, newest-wins and fallback to an older record, and one-line rendering of hostile multi-line notes and paths. They also cover the empty, note-only and outside-only renderings.

## Open issues
- The plan named the error helper `errCloseouts`, but `review_test.go` already declares that name. I named mine `failCloseouts`.
