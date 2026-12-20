---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The block is lifted. Part (a), #1171, is on main: `mirror.Item` now carries `CreatedAt` and an `Issue()` conversion, and `Tick` caches the identity and checks for an unloaded mirror before doing anything else. This is part (b). Candidate selection on the tick moves to the mirror only, and the live re-read plus the admission gate move into the claimed job. The change is internal Go code inside `internal/triage` (candidates.go, deps.go, run.go) and its tests, so only the engineer needs to plan it.

## Routing
- triage:engineer: the plan splits `consider` into a mirror-only check and a job-side `admit`, drops the live `BlockedBy` fallback on the tick, adds the claim re-read with a timeout, and adds the three named tests.
- worker engineer: Go change in `internal/triage` with unit tests, kept green under `make lint test`.

## Open issues
- The issue requires the owner to see any plan that touches admission (the timeline and permission gate) before approving it. This plan moves that gate from the tick into the claimed job, so it needs that owner review.
- Part (c), #1173, comes after this one and should wait for this change to land.
- Open issue #1279 (removed blocked-by links staying in the mirror) also touches how blockers in the mirror are handled. With this change, an issue whose blockers are unknown is held for the tick instead of triggering a live read. The two changes should be checked against each other.
