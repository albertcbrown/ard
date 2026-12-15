---
role: engineer
status: done
attempt: 1
---
Plans a 1m triage default, a tick that decides only from the in-memory mirror with live re-reads and admission checks moved into job or off-tick goroutines, and a `loop.overrun` watchdog shown in the command center. Size L, risk medium-high because the intake and approval paths move off the tick and need concurrency care.

## Open issues
- `.ard/config.yaml` line 20 still says triage defaults to 15m; agents may not edit it, so a maintainer should change that comment by hand.
- The sweep and fan-in gate need timeline and permission reads, so the plan runs them in short off-tick goroutines with their own timeouts instead of on the tick. A maintainer should confirm this reading of the decision.
- The optional goroutine-dump signal is left out: SIGUSR1 is already used for wake in `internal/servecmd/wake_unix.go`, so it needs another signal and a follow-up issue.
- Open lint issues touching `internal/config` (#1104, #1109) may conflict slightly with the defaults edit.
