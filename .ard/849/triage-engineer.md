---
role: engineer
status: done
attempt: 1
---
Raises the 5 s waits to 30 s in three tests that exec a temp script (setupcmd, ui and servecmd). It also adds an optional `StatsTimeout` to the local executor's options, defaulting to 5 s, so the servecmd test can inject a longer docker timeout. Size S, risk low.

## Open issues
None.
