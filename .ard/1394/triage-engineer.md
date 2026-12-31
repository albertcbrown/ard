---
role: engineer
status: done
attempt: 2
size: L
risk: medium
areas: [security, privacy]
---
Refreshes the plan against main: the dock pane (#1393) has landed, so the pane step and the command-center doc line now apply. Adds an `internal/operator` package with a redacted, untrusted-marked event feed, a restart-safe cursor, tier classification and the `operator.wake` key. Size L, risk medium because it writes redacted data to disk and adds a background goroutine.

## Open issues
- The no-gap, no-duplicate guarantee covers stored events only; mirror and log records are best effort.
- The pane shows the persona hint when no persona exists, so feed lines stay hidden until the persona slice lands.
