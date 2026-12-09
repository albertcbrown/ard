---
role: engineer
status: done
attempt: 1
---
Adds fake-client conformance runs that exercise the three previously unused clienttest options (WithEventualConsistency, WithRequiredCheck, WithRulesUnavailable).

## Changes
- internal/github/fake/fake_test.go: extracted a `seedPR` helper shared by TestConformance; added TestConformanceEventualConsistency, TestConformanceRequiredCheck and TestConformanceRulesUnavailable.

## Testing
Ran `go test ./internal/github/...` and gofmt; all pass. Did not run `make lint test` or the coverage profile.

## Open issues
None.
