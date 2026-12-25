---
role: engineer
status: done
attempt: 1
---
Adds tests that call SizeRank, RiskRank and IsEscalation by name, covering the three untested functions in the triagelevel package.

## Changes
- internal/triagelevel/triagelevel_test.go (new): table tests for SizeRank, RiskRank (known values, ranks matching list order, unknown values return -1) and IsEscalation (all four reasons true; empty, unknown and wrong-case false).

## Testing
Ran `go test ./internal/triagelevel/`; passes. gofmt reports nothing. Did not run `make lint test`.

## Open issues
None.
