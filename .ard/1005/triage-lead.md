---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported two unchecked fmt.Fprintf return values in the test fake for the GitHub client. This is a narrow, single-file lint fix with no behaviour change, so it needs only the engineer's plan and the engineer worker.

## Routing
- triage:engineer: confirm the fix for both reported lines (850 and 885) and that make lint test passes.
- worker engineer: small code change in the GitHub fake package.

## Open issues
- Open issue #971 also plans changes to internal/github/fake. The two changes may touch the same file, so whichever lands second may need a rebase. That does not block this fix.
