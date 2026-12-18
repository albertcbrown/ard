---
role: engineer
status: done
attempt: 1
---
Removes the unused `noWorkers` field from the worker `Loop` struct, which the `unused` linter reported.

## Changes
- internal/worker/loop.go: deleted `noWorkers bool`; gofmt realigned the remaining fields.

## Testing
No references to the field exist. `go build ./...` and `go test ./internal/worker/` passed (run on the first edit; the second edit only re-applied gofmt alignment). `gofmt -l` is clean and `go vet ./internal/worker/` passes. I did not run `make lint`. No new tests, since behaviour is unchanged.

## Open issues
None.
