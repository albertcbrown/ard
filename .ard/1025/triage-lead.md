---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported errcheck findings in one file of internal/logtail: an unchecked deferred close of a read-only file and unchecked best-effort temp and tail file removals. This is a narrow fix in a single package with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: choose how each call is handled (explicitly discard the error, or ignore a not-exist error where that fits) and plan the `make lint test` run.
- worker engineer: small code change in internal/logtail/logtail.go, plus tests if needed.

## Open issues
None.
