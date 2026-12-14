---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner flagged two gosec suppressions in internal/effects/dryrun.go, where SHA-1 builds the synthetic commit SHA that the dry-run effects layer reports. This is a narrow fix in one file: switch to a hash gosec accepts, such as SHA-256 cut to 20 bytes so the result still looks like a 40-hex git SHA, then remove both directives. Only the engineer needs to plan it.

## Routing
- triage:engineer: choose the replacement hash, check that tests or callers do not rely on the exact synthetic SHA values or their length, and set the test run (make lint test).
- worker engineer: single-file code change in internal/effects with any test updates.

## Open issues
- If the team wants to keep SHA-1 here, the alternative is for a human to add these two fingerprints to the lint baseline instead of changing code.
