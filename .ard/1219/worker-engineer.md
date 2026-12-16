---
role: engineer
status: done
attempt: 1
---
Removes the unused `openIssues` helper from the scanner package's test harness, which the lint scanner flagged as unused.

## Changes
- internal/scanner/harness_test.go: deleted `(*harness).openIssues`. `(*Pipeline).openIssues` in pipeline.go is separate and untouched.

## Testing
`go vet ./internal/scanner/` and `go test ./internal/scanner/...` pass. No new tests, since this is a deletion of an uncalled helper.

## Open issues
- `make lint` printed a parse error for `internal/roles/testdata/docs/skips/src/_x.go` (unexpected EOF). This file is not part of the change. I did not run the full `make test`, and I did not check whether the error also appears without the change.
