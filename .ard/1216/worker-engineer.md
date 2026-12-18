---
role: engineer
status: done
attempt: 1
---
Removes the unused embedded no-op runner from the `recGit` fake in the workspace package's prepare test, clearing the `unused` lint finding.

## Changes
- internal/executor/workspace/prepare_test.go: deleted the embedded `nopGit` field from `recGit`, which already implements all four runner methods. The `nopGit` type in remove_test.go stays because that file uses it.

## Testing
`gofmt -l`, `go vet ./internal/executor/workspace/` and `go test ./internal/executor/workspace/...` all pass. I did not run `make lint`.

## Open issues
None.
