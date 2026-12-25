---
role: engineer
status: done
attempt: 1
---
The mirror poller now re-reads the blocked-by edges of open `ard:waiting` issues every 5 minutes, so a link removed on GitHub (which does not change `updated_at`) stops blocking the gate. It runs in the mirror loop, not on the triage tick.

## Changes
- `internal/mirror/poller.go`: new `WaitingEvery` (5m), `refreshWaiting`, called after a successful delta poll (including 304). A resync resets the timer. Failed reads keep the old edges.
- `internal/mirror/poller_test.go`: `blockErr` on the stub, plus tests for the 5m refresh, error handling (also skips non-waiting issues and PRs), and no repeat right after a resync.
- `docs/proposal.md`: the mirror paragraph now states the 5-minute refresh.

## Testing
`make lint test` passes. New tests use the stub reader; the existing `SetBlockers` event path is unchanged.

## Open issues
- No GitHub-fake end-to-end test was added; the poller tests cover the removal-without-`updated_at` case with the stub reader.
- I did not check `internal/servecmd` dispatch to confirm the wake-up on an edge change, and I made no change there.
