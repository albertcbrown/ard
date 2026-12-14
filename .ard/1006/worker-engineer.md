---
role: engineer
status: done
attempt: 1
---
Fixes the errcheck findings in internal/jobpost so lint is clean there. No behaviour change.

## Changes
- post.go: `readKey` defers `_ = f.Close()` (read-only file); `serve` ignores the fallback `srv.Close()` error explicitly.
- post_test.go: new `mustWrite` and `mustChmod` helpers that fail the test on error, used for all WriteFile and Chmod calls; `os.MkdirAll` and `os.Remove` are checked with `t.Fatal`; the `net.Listen` error for `busy` is now checked; deferred Close calls and the permission-restoring chmod ignore errors explicitly.

## Testing
`go test ./internal/jobpost/` passes. `golangci-lint run ./...` in internal/jobpost reports 0 issues. gofmt is clean. I did not run the full `make lint test`.

## Open issues
None.
