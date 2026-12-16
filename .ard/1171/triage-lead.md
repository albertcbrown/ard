---
role: lead
status: blocked
attempt: 1
---
This is part (a) of a three-part split of the triage tick work. It adds the mirror creation time, a cached identity, an unloaded-mirror guard and a mirror-based `enabledAt`. The issue sets #1110 as its prerequisite, and #1110 has not landed on main: the triage default is still 15m in `internal/config/defaults.go` and there is no `loop.overrun` watchdog in `internal/`. So it waits.

## Routing
None while blocked. Once #1110 merges, route to triage:engineer, which refreshes steps 2–5 and the tests against the new main, and to worker engineer for the Go changes in `internal/mirror`, `internal/triage` and `internal/servecmd`.

## Open issues
- Waits for #1110 to merge. Its plan on main still lists steps 2–13, including the steps split out into this issue, #1172 and #1173. Trim that plan to the 1m default and the watchdog first, or the #1110 worker may implement this issue's steps too.
- Technically, steps 2–5 do not depend on the 1m default or the watchdog. A maintainer can lift the block if they want this part to run in parallel with #1110.
