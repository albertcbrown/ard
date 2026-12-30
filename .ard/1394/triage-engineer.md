---
role: engineer
status: done
attempt: 1
size: L
risk: medium
areas: [security, privacy]
---
Adds a new `internal/operator` package that writes a redacted, untrusted-marked event feed with a restart-safe cursor and a tier classifier, plus the `operator.wake` config key, wiring in serve and docs. The plan has ten steps and tests for restart, redaction, tiers and config. Size L, risk medium because it writes redacted data to disk and adds a background goroutine.

## Open issues
- The dock pane is not on the default branch at triage time, so the worker should recheck and skip the pane step if it has still not landed.
- The no-gap, no-duplicate guarantee covers stored events only; mirror and log records are best effort.
