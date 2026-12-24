---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A missing-tests scanner finding: three exported helpers in the leaf package internal/triagelevel (SizeRank, RiskRank, IsEscalation) have no test that calls them by name. The fix is a new unit test file in that package with no production code change, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the test file and the cases (known values, unknown values returning -1 or false, each escalation reason) and the test run.
- worker engineer: add table-driven unit tests in internal/triagelevel.

## Open issues
- Issue 1329 is a separate missing-tests finding for the same package (ValidArea). It is not a duplicate, but both will likely create internal/triagelevel/triagelevel_test.go, so the second PR to land may need a rebase; a maintainer may prefer to have one worker cover both.
