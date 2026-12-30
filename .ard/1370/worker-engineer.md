---
role: engineer
status: done
attempt: 1
---
The summary loop bound `w.snap.Take` while `w.snap` was still nil (serve sets it after `registerLoops`), so every tick panicked. The loop now reads `w.snap` at tick time and skips, logging once, while no taker is set.

## Changes
- `internal/servecmd/statussummary.go`: `snap` is a late-bound closure returning `(Snapshot, bool)`. `Tick` logs `status.summary_skipped reason=no_snapshot` once (guarded by `l.mu`) and returns without writing when the taker is nil. `facts` now takes the snapshot.
- `internal/servecmd/serve.go`: comment on `registerLoops` recording the audit. Only the summary loop reads `w.snap`, and `w.host` is read only by the snapshot taker, so no other loop binds early.
- `internal/servecmd/statussummary_test.go`: updated the existing literal. Added `TestSummaryLoopNilSnapshotSkips` (two ticks, no write, one log line) and `TestSummaryLoopWiringOrder`. The second test builds the loop through the real `registerLoops`, ticks (skips), then sets `w.snap`, ticks again and finds the `ard:summary` section on the GitHub fake.

## Testing
`go test ./internal/servecmd/` passes, and `go vet` and `gofmt` are clean on the package. I did not run `make lint test` for the whole repo.

## Open issues
None.
