---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner flagged one errcheck suppression on the deferred transaction rollback in the scanner database package. The fix is a one-line change in a single file with no behaviour or interface change, so only the engineer needs to plan it.

## Routing
- triage:engineer: give the one-line replacement for the suppressed deferred rollback in internal/state/scannerdb/findings.go, plus the lint and test run.
- worker engineer: small code change confined to one file.

## Open issues
- Issue 1075 fixes the same directive pattern in internal/state, and issue 1101 does the same for internal/state/sqlitex. The plan for 1075 includes a grep over internal/state that also matches this subpackage. Use the same discard idiom in all three and keep each change inside its own package so the pull requests do not overlap.
