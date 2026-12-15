---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported one low-severity staticcheck QF1001 finding: a negated condition in a test file in internal/committer can be simplified with De Morgan's law. The fix is a one-line rewrite of a test condition with no behaviour change, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the equivalent rewritten condition and the lint and test runs.
- worker engineer: rewrite the boolean expression in the committer test file.

## Open issues
None. Sibling QF1001 findings in other packages are tracked in separate issues and do not block this one.
