---
role: engineer
status: done
attempt: 1
---
Classifies a push rejected with only GitHub's generic `[remote rejected] (failed)` as transient, so close-out's existing retry covers it. Named reasons stay permanent.

## Changes
- internal/gitx/write.go: new helper `bareRemoteFailed` matches a line ending in exactly `[remote rejected] (failed)`; `classifyPush` returns ErrTransient for it after the stale, non-fast-forward and protected cases. Doc comment updated.
- internal/gitx/gitx_test.go: `TestClassifyPush` cases for the recorded output (porcelain and no-tab), `(failed hook)` and `(failed: denied)` staying permanent, and GH006 and stale-lease winning over a bare failure.

## Testing
Ran `go test ./internal/gitx/`: passes. gofmt is clean. I did not run `make lint test`.

## Open issues
- The close-out push failure on the third issue in the report may have a different cause; this change covers only the bare `(failed)` rejection.
