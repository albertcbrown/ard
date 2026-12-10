---
role: engineer
status: done
attempt: 1
---
Makes the dashboard explain why the system is idle or blocked: the snapshot now carries blocking reasons, an idle reason with next scan/triage times, and needs-you items, and per-loop outcomes feed them. This round merges main into the branch and resolves four conflicts.

## Changes
- internal/snapshot, internal/ui, internal/controller, internal/servecmd, loops and limits: idle and blocking reasons, NeedsYou items, per-loop Outcome hooks, as in the earlier rounds.
- Merge with main's tick-timer work: tick info now uses main's NextAt/Backoff/Active fields; the branch's own Next field is gone and idle.go and idle_test.go read NextAt.

## Conflicts
- internal/controller/controller.go: kept main's TickInfo fields and recordNext(loop, at, backoff); removed the branch's duplicate recordNext.
- internal/controller/scheduler.go: kept main's backoff tracking, dropped the branch's extra recordNext call.
- internal/snapshot/snapshot.go: TickView uses NextAt, Backoff, Active; the Ticks copy passes them.
- internal/ui/view.go: kept both idleTail (branch) and countdown (main).

## Testing
go vet and go test pass for snapshot, controller, ui, servecmd and limits (including notify). gofmt is clean on the touched packages. No conflict markers remain.

## Open issues
- Three earlier non-blocking review findings remain unchanged: per-loop Outcome scenario tests, NeedsYou map-order flicker, and duplicate NeedsYou items per issue.
