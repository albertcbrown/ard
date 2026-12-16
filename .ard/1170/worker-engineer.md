---
role: engineer
status: done
attempt: 1
---
Adds table-driven unit tests that call the exported label helpers Blocked, HasLabel and HasAny by name, which the missing-tests scanner reported as untested. No production code changes.

## Changes
- internal/prgate/prgate_test.go: TestBlocked, TestHasLabel and TestHasAny, covering the cases in the plan (each blocking label, case-insensitivity, nil/empty inputs, prefix and non-match cases).

## Testing
Ran `go test ./internal/prgate/`: passes. gofmt reports no changes. Did not run `make lint test`; only the one package was tested.

## Open issues
None.
