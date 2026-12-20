---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The block is lifted: the prerequisite, #1110, is now on main. The triage default is 1m in `internal/config/defaults.go`, and the `loop.overrun` watchdog is in `internal/controller/scheduler.go`. This is part (a) of the mirror-only triage tick series. It adds `CreatedAt` and `Item.Issue()` to the mirror, caches the identity off the tick, guards `Tick` on an unloaded mirror and makes `enabledAt` read the mirror. It is an internal Go change, so only the engineer needs to plan it.

## Routing
- triage:engineer: check steps 2–5 and the tests against current main. `Tick` still calls `Reader.Identity` and `mirror.Item` has no `CreatedAt` yet. Keep the plan to part (a) so the work does not overlap #1172 or #1173.
- worker engineer: Go changes in `internal/mirror`, `internal/triage` and `internal/servecmd`, with unit tests and a scheduler test for the stale mirror.

## Open issues
- There is no architect role. The change touches three packages but adds no dependency and no stored data. It only adds an exported mirror helper and a `Deps` field, so the engineer plan is enough.
- #1172 and #1173 build on this part. They should not start until this one merges.
