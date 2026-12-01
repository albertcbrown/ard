---
role: engineer
status: done
attempt: 1
---
Adds doc comments to GuardError.Error and GuardError.Unwrap, clearing the two docs-scanner findings. Comment-only; behaviour is unchanged.

## Changes
- internal/committer/errors.go: doc comments above Error and Unwrap, each starting with the method name.

## Testing
gofmt -l reports nothing; go test ./internal/committer passes. No new tests, since only comments changed. I did not run the full `make lint test`.

## Open issues
None.
