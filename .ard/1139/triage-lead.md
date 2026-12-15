---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported one staticcheck QF1012 quick-fix in a test file in the closeout package: a strings.Builder write wraps a Sprintf call where a direct Fprintf would do. This is a one-line, test-only change with no change to behaviour or interfaces, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the one-line rewrite in the closeout cause test and the test and lint run that verifies it.
- worker engineer: apply the test-only lint fix.

## Open issues
- Issue 1145 covers a different lint finding (ST1018) in the same package. The two fixes are independent but could touch the same files, so they may conflict when merged.
