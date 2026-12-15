---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported errcheck findings: Close calls whose errors are ignored in the scannerdb package. Three are in production files (db.go, findings.go, runs.go) and the rest are in db_test.go. The fix stays inside one package and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list each Close call site and how to handle it. Production paths should return or join the error where that makes sense. Test cleanups can fail the test or discard the error on purpose. The plan should end with a make lint test run.
- worker engineer: a small code change in one package, checked by the existing tests.

## Open issues
- Other open lint issues cover neighbouring packages (internal/state, internal/state/sqlitex), but none names files in scannerdb, so this issue does not overlap them.
