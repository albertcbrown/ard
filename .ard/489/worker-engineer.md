---
role: engineer
status: done
attempt: 1
---
Adds the missing doc comments to the three exported error methods in internal/config, so the docs scanner no longer reports them. Comments only; no behaviour change.

## Changes
- internal/config/errors.go: doc comments on Error.Error, Errors.Error and Errors.Unwrap, each starting with the method name.

## Testing
Ran `go test ./internal/config` (pass) and `gofmt -l internal/config` (clean). Did not run `make lint`. No new tests, as the plan says.

## Open issues
None.
