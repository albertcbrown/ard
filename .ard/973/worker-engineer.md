---
role: engineer
status: done
attempt: 1
---
The mirror now emits change events, a dispatcher turns them into debounced loop wakes, the approvals watch reads only mirror data (no searches, no per-issue blocker sweep), and claiming loops pause while the last poll is older than three intervals.

## Changes
- `internal/mirror`: `events.go` (`Event`, `Subscribe`; events come from every mutator by diffing old and new, delivered after the lock is released, none before the first load, none for a repeated change); `stale.go` (`Staleness`, `StaleAfter`).
- `internal/controller`: `ApprovalWatch` now takes `Waiting` and `Release` (same release decision as before); `Deps.Stale` gate in the scheduler for `Claims()` loops, logging `mirror.stale` and `mirror.fresh` once and waking claiming loops on recovery; `NoBackoffer` so the mirror loop retries every interval; new wake reasons; `Owners` exported.
- `internal/servecmd`: `dispatch.go` (event-to-wake mapping and `waitingFromMirror`), wiring in `serve.go`, mirror loop `NoBackoff`. The dispatcher lives here, the fallback the plan names, so `controller` does not import `mirror`.
- `internal/snapshot`, `internal/ui`: `MirrorStale` and a `claims paused` stamp suffix (ASCII fallback kept).
- `docs/proposal.md`: waiting row, approvals paragraph, slot pool, interval line, mirror paragraph, kill-switch list.

## Testing
`go test ./...` passes. `make lint` runs `go vet` clean; its gofmt step only reports a parse error in an existing testdata file (`internal/roles/testdata/docs/skips/src/_x.go`), unrelated. New tests: mirror events and staleness, approvals watch, `TestStalePausesClaims` (fake clock), dispatcher cases, `TestApprovalsReleaseFromMirror`, UI stamp.

## Open issues
- The stale pause covers every loop with `Claims() == true`, so merges, scanner filings and stale closes pause too, as the plan says.
- Not built: the controller-level wake timing test with a fake poll (dispatcher and `WakeLoops` are tested separately), and the snapshot derives `MirrorStale` from the last poll age without the start-up grace the controller gate has.
