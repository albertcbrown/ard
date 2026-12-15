---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found one staticcheck QF1001 issue: a boolean condition in a test file in the timefmt package can be simplified with De Morgan's law. The fix is a one-line rewrite in a test, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the rewritten condition keeps the same logic and that the lint and test run is clean.
- worker engineer: one-line rewrite of the condition in the timefmt test file.

## Open issues
None. No other open issue touches internal/timefmt.
