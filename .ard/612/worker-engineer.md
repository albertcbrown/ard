---
role: engineer
status: done
attempt: 1
---
Removes the self-comparisons in `TestSharedParts` that staticcheck SA4000 flagged, by comparing two separately obtained values instead.

## Changes
- internal/servecmd/reaping_test.go: closer and committer checks now call each accessor twice into separate variables and compare those; error messages unchanged.

## Testing
`go test ./internal/servecmd -run TestSharedParts` passes. A full package run exceeded the 2-minute tool timeout, and I did not run `make lint test`.

## Open issues
- Full package tests and the linter were not run here.
