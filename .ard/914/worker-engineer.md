---
role: engineer
status: done
attempt: 1
---
Fixes the four errcheck findings in internal/closeout: deferred Close errors are discarded explicitly, and test setup errors now fail the test.

## Changes
- internal/closeout/fetched.go: `defer func() { _ = root.Close() }()` and the same for `f.Close()` (read-only handles, result already computed).
- internal/closeout/fetched_test.go: check the errors from `os.Mkdir` and `os.Symlink` with `t.Fatal`.

## Testing
`go test ./internal/closeout/` passes; gofmt reports nothing. `make lint` was not run here.

## Open issues
None.
