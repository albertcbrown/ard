---
role: engineer
status: done
attempt: 1
---
Checks the error returned by `AddLabels` in `TestRunnerRelease` and fails the test if it errors, which clears the errcheck finding.

## Changes
- internal/deps/deps_test.go: the `AddLabels` call in `TestRunnerRelease` now fails the test on error.

## Testing
Ran `go test ./internal/deps/`, which passed, and `gofmt -l`, which reported nothing. I did not run `make lint`.

## Open issues
- Issue #1318 also touches internal/deps, so whichever change merges second may need a rebase.
