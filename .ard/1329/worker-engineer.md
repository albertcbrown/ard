---
role: engineer
status: done
attempt: 1
---
Adds a test that calls `ValidArea` by name, so the missing-tests finding for the triagelevel package is resolved. No production code changes.

## Changes
- internal/triagelevel/area_test.go (new): `TestValidArea` checks every entry of `Areas` is valid and that "", "Security", "data_loss", " security" and "unknown" are not.

## Testing
Ran `go test ./internal/triagelevel/` (pass) and gofmt (clean). Did not run `make lint test`.

## Open issues
None.
