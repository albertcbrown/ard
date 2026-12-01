---
role: engineer
status: done
attempt: 1
---
Adds a unit test that calls `StatusError.Error` by name, so the scanner's missing-tests finding for the kube api package is covered.

## Changes
- `internal/executor/kube/api/client_test.go` (new): `TestStatusErrorError` with `forbidden` and `empty fields` cases, plus a `wrapped` case that wraps with `%w` and recovers the error through `errors.As`.

## Testing
Ran `go test -cover ./internal/executor/kube/api/`; it passes, and gofmt reports nothing. I did not run `make lint test`.

## Open issues
None.
