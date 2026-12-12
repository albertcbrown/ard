---
role: engineer
status: done
attempt: 1
---
Turns the Dashboard Jobs box into a per-role table: jobs ended this session (failures marked) plus spend for session, 24h, 7d and 30d. The running-job lines are gone, and the title shows `N jobs`.

## Changes
- internal/snapshot: `StateSource` gains `CountEndedSince`; new `RoleJobs` and `Snapshot.SessionJobs`, filled with one call per Take when the session start is known; an error goes to `fail("session jobs", ...)`.
- internal/ui/dashboard_jobs.go (new): table with S/M/L bands by width, dynamic column widths, drop order (key and running lines, 30d, 7d, jobs column, rows folded into `+N more roles`), `-`/`$0.00`/`$x+` cells, red failure count, yellow name for a role capped now.
- internal/ui/dashboard.go, dashfocus.go: new title, old `jobsRows` removed; Jobs is no longer selectable and enter on it does nothing (no toast).
- Goldens regenerated (dashboard, focus, run-now); `dashBusy` fixture gains roles and session jobs.
- docs/proposal.md: view 1 paragraph updated.

## Testing
Ran `go test ./internal/ui ./internal/snapshot ./internal/servecmd`, all pass; gofmt clean. Added `TestSessionJobs` (sorted counts, no call without a session start, error reporting), table tests for widths 26/41/52 and heights 4/10/15 (no roles, one, six, long names, unpriced, failed, jobs-only; no row wider than the box), content/alignment/fold tests, a title count test, and an enter-on-Jobs check. `go test ./...` timed out at the two-minute tool limit, so the full suite was not run.

## Open issues
- The footer hint for Jobs: its box hint was already empty, and I found no other Jobs-specific hint text.
- No index on `jobs.ended_at`, as the plan says (counts are session-only).
