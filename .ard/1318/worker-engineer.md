---
role: engineer
status: done
attempt: 1
---
Sets the engineer's Blocked by links before `ard:triage:engineer:done` is added and before the triage loop is woken, and makes the gate and the worker claim treat a triage job still in close-out as busy. A worker can no longer start before the links exist.

## Changes
- `internal/closeout/closeout.go`, `wake.go`: the Dependencies hook now runs before `finish` (labels, job completion) and before `wake`. Order: links, `:done`, wake. A hook failure is still only logged.
- `internal/triage/fanin.go`, `loop.go`: the gate also waits while a triage job has an open close-out (`Store.OpenCloseouts`).
- `internal/worker/candidates.go`, `loop.go`: the claim skips an issue whose triage job is still closing.
- `docs/proposal.md`: states the order and the claim and gate rule.
- Tests: `wake_test.go` (order; resume re-runs the hook), `fanin_test.go` (gate waits on open close-out), `candidates_test.go` (not claimed in close-out).

## Testing
`go test ./internal/closeout ./internal/triage ./internal/worker ./internal/docscheck` passes, and `go vet` on the three changed packages is clean. I did not run the full `make lint test`.

## Open issues
- Not done: the plan's live `BlockedBy` read in `blockerGate`. `TestGateBlockersMakeNoLiveCall` and the mirror-only design from #1279 require the gate to make no live call, so I left it alone. The ordering and busy guards close the race on their own. A human should decide whether to relax that rule.
- Not added: an end-to-end gate test with `require_approval: false` and an immediate wake. The ordering test and the gate-waits test cover the two halves.
- The plan's "hook failure does not fail the close-out" test is not added. The hook has no error return, so there is nothing to fail.
