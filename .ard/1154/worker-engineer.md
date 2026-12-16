---
role: engineer
status: done
attempt: 1
---
Adds unit tests that call Ceiling, Override.SetLog and TokenCap.Blocked by name, so the missing-tests scanner no longer reports them. No production code changes.

## Changes
- internal/budget/override_test.go: TestCeiling (four inputs, plus Floor <= Ceiling) and TestOverrideSetLog (a logger set after construction receives the budget.override event; SetLog(nil) is silent and does not panic).
- internal/budget/tokens_test.go: TestTokenCapBlocked, a table covering the used == cap, remaining < worst and worst > cap boundaries.

## Testing
Ran `go test ./internal/budget/` (pass) and gofmt on the package (clean). Did not run `make lint test`.

## Open issues
None.
