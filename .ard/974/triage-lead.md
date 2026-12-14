---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is part 5 of the mirror series. It moves candidate selection in the triage, worker, reviewer, reviewfix and merger loops from GitHub searches to the in-memory mirror, and keeps the live re-read before each claim. Parts 1 to 4 have landed on main, including the `internal/mirror` package, the poller, the change events and the stale pause, so the work can start now. The engineer plans it and the engineer worker builds it.

## Routing
- triage:engineer: plan the per-loop changes, the abort-on-disagreement and no-`BlockedBy` tests, and the `docs/proposal.md` updates. The plan should also decide whether to stop after a coherent subset of loops if the change is too large for one PR.
- worker engineer: a Go change across the controller loops, with unit tests and a docs update.

## Open issues
- This is a cross-package change of size M to L. The repository has no architect or documentation-planner triage role, so the engineer's plan carries the design and the update to `docs/proposal.md`.
- The plan for open issue #957 also touches `docs/proposal.md`. Expect merge conflicts if both are in flight at the same time.
- Part 6 (the PR mirror, and prwatch no longer listing every PR) is out of scope here.
