---
role: engineer
status: done
attempt: 1
---
Rewrites one test condition in the committer tests using De Morgan's law, which clears the staticcheck QF1001 finding. The logic is unchanged.

## Changes
- internal/committer/committer_test.go: line 196 condition changed from `!(A && B)` to `(!A || !B)` form.

## Testing
Ran `go test ./internal/committer/`, which passed. gofmt reports no issues. I did not run `make lint`.

## Open issues
None.
