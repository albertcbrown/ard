---
role: engineer
status: done
attempt: 1
---
Refreshed the plan against current main: it adds creation time and an `Issue()` conversion to mirror items, caches the GitHub identity off the tick, returns early from `Tick` on an unloaded mirror, and makes `enabledAt` read the mirror. Size M, risk medium.

## Open issues
- `Candidates` returns open items only, so the plan adds `Mirror.All()` (also on `mirrortest.Live` and the `triage.Mirror` interface) to keep counting closed issues in `enabledAt`.
- With an empty cached identity the first tick only starts the lookup; the plan wakes the loop afterwards so there is no full interval of delay. A maintainer may drop the wake.
- Open issue #1269 names `internal/mirror` and `internal/servecmd/triage.go`, so it may overlap this one.
