---
role: engineer
status: done
attempt: 1
---
Mirror change events now wake the right loops through a dispatcher, claims pause while the mirror is stale, and the approvals watch reads waiting issues and their blockers from the mirror instead of searching GitHub. This round fixes the review finding that a waiting issue with no stored blocker edges was released.

## Changes
- internal/mirror: change events (`Subscribe`) and `Staleness` / `StaleAfter`.
- internal/controller: stale claim gate in the scheduler, `Deps.Stale`, `WakeMirrorFresh` and `WakeReviewDone`, and a mirror-backed `ApprovalWatch`.
- internal/servecmd: wake dispatcher, `waitingFromMirror`, and serve wiring. `waitingFromMirror` now skips a waiting issue with no edges (unknown, not "all closed").
- internal/snapshot, internal/ui: `MirrorStale` and "claims paused" in the as-of stamp. The snapshot import is moved into the module import group.
- docs/proposal.md: updated for the above.

## Testing
`go vet` and `gofmt` are clean on the touched packages. `go test ./internal/servecmd ./internal/snapshot ./internal/controller` passes. Added `TestWaitingWithoutEdgesIsUnknown`.

## Review findings
- internal/servecmd/dispatch.go:87: fixed: a waiting issue with zero edges is skipped, with a test.
- internal/controller/approvals.go:98 (release while stale): not changed. The proposal says the approvals loop keeps running during a stale pause. With the edge-less skip, a release only rests on edges that were read.
- internal/servecmd/dispatch.go:87 (cross-repo blocker close): not changed. This is a known gap that the proposal accepts. The 30 min resync covers it.
- internal/snapshot/open.go:84 (no start-up grace): not changed. The dashboard may briefly disagree just after start. The import order is fixed.

## Open issues
None.
