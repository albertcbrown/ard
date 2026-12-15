# Plan for #1170

## Implementation

### Steps
1. Edit `internal/prgate/prgate_test.go` (package `prgate`; it already imports `labels` and `strings`). Add three table-driven tests that call the helpers by name. No production code changes.
   - `TestBlocked`: calls `Blocked`.
   - `TestHasLabel`: calls `HasLabel`.
   - `TestHasAny`: calls `HasAny`.
2. Run `go test ./internal/prgate/`, then `make lint test`.

### Network inputs
None.

### Test plan
All cases are in `internal/prgate/prgate_test.go`. Test command: `go test ./internal/prgate/`, then `make lint test`.
- `TestBlocked`:
  - each of `labels.NeedsHuman`, `labels.Hold`, `labels.TestsFailed` and `labels.ExecutorFailed` alone returns true.
  - an upper-case copy of one of them returns true.
  - an unrelated label returns false.
  - a nil slice returns false.
  - an empty slice returns false.
  - a blocking label among others returns true.
- `TestHasLabel`:
  - exact match returns true.
  - a different-case match returns true.
  - a missing label returns false.
  - a nil `have` returns false.
  - an empty `want` against a non-empty list returns false.
  - a prefix of a label returns false.
- `TestHasAny`:
  - one of several wanted labels present returns true.
  - none present returns false.
  - an empty `want` returns false.
  - a nil `have` returns false.
  - a case-insensitive match returns true.

### Risk
Low. Only a test file changes. No protected paths, public interfaces, migrations, security-sensitive code or concurrency are touched.

### Size
S. One file touched: `internal/prgate/prgate_test.go`, about 60 added lines.
