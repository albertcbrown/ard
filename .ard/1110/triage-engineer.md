---
role: engineer
status: done
attempt: 1
---
Refreshed the plan against main: the triage default moves to 1m, ticks decide only from the in-memory mirror, live re-reads and admission checks move into claimed jobs or short off-tick goroutines, and a `loop.overrun` watchdog is shown in the command center. The plan has 13 steps, size L, risk medium-high because intake and approval work leaves the tick and needs concurrency care.

## Open issues
- `.ard/config.yaml` still has the triage default comment at 15m. Agents may not edit it, so a maintainer should change it by hand.
- The sweep and fan-in gate need timeline and permission reads, so the plan runs them in short off-tick goroutines with their own timeouts rather than on the tick. A maintainer should confirm this reading of the decision.
- The optional goroutine dump is left out: SIGUSR1 is already used for wake in `internal/servecmd/wake_unix.go`, so it needs a different signal and a follow-up issue.
- Open issue #1121 plans edits to `internal/config/defaults.go`, `internal/ui`, `docs/proposal.md` and `docs/site/command-center.md`, so it may conflict with this change.
