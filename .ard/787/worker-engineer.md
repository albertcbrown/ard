---
role: engineer
status: done
attempt: 1
---
Removes a dead assignment in `TestHoldLabelCall` that staticcheck reported as SA4006. The test only checks the recorded calls, so the reassigned model was never read.

## Changes
- internal/ui/hold_test.go: `m.Update(cmd())` now discards its results instead of reassigning `m`.

## Testing
Ran `go test ./internal/ui` and `go vet ./internal/ui`; both pass. I did not run `make lint` or golangci-lint, so the SA4006 finding is not confirmed cleared.

## Open issues
None.
