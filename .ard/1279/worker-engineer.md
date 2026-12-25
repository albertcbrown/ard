---
role: engineer
status: done
attempt: 1
---
The mirror poller now re-reads the blocked-by edges of open `ard:waiting` issues every 5 minutes (`WaitingEvery`). It does this inside the mirror loop, so a link removed on GitHub, which does not change `updated_at`, is seen without a resync and the triage tick gains no GitHub call. This round adds the end-to-end test the review asked for.

## Changes
- `internal/mirror/poller.go`: `WaitingEvery`, `lastWaiting` and `refreshWaiting`, called from `Poll` after a successful delta. A resync resets the timer.
- `internal/mirror/poller_test.go`: unit tests for the refresh, the skip rules, read errors and no repeat after a resync.
- `internal/triage/mirror_test.go`: new `TestRemovedEdgeReleasesWaitingIssueViaPoller`. It uses the GitHub fake as the poller's `Reader`, removes the edge with `RemoveBlockedBy` without bumping `updated_at`, and polls at 2m and 6m. The gate keeps the issue waiting at 2m and releases it to the worker at 6m.
- `docs/proposal.md`: the mirror sentence describes the 5-minute refresh.

## Testing
`go test` on `internal/triage`, `internal/mirror` and `internal/docscheck` passes. `go test -race -run 'RemovedEdge|Gate|Blockers' ./internal/triage` passes, and `go vet ./internal/triage` is clean. I did not run the full `make lint test`. An earlier full `-race` run of three packages hit the 2-minute tool timeout.

## Review findings
- `internal/mirror/poller_test.go:216` (blocking, end-to-end test missing): fixed. I put the test in `internal/triage` because the gate lives there and its tests already use the fake. The test uses the real `Poller`.
- `internal/mirror/poller.go:85` (non-blocking, wake check): checked, no change. `dispatch.go` wakes the approvals watch on `KindBlocker` for an open waiting issue. `waitingFromMirror` skips an issue with no edges, so when the last edge is removed the approvals watch does nothing. The triage gate then removes `ard:waiting` on its next tick.

## Open issues
- A removed last edge is acted on at the next triage tick, not by an immediate wake. Waking triage on `KindBlocker` would change the existing dispatcher test's expected wakes, so I left it for a follow-up.
