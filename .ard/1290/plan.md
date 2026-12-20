# Plan for #1290

## Implementation

### Steps
1. Edit `internal/prgate/checks_test.go` (existing, package `prgate`): add `TestResolveApps`, table-driven, calling `ResolveApps(ctx, required, statuses, lookup)` by name. Add imports `context`, `errors` (and `fmt` only if needed). The lookup is a fake closure that records the slugs it was called with and returns ids from a map, or an error. Reason: the scanner finding is that no test calls `ResolveApps` (`internal/prgate/checks.go:177`).
2. Run `go test ./internal/prgate/ -run TestResolveApps -cover`, then `make lint test`. No production code changes.

### Network inputs
None.

### Test plan
File: `internal/prgate/checks_test.go`, function `TestResolveApps`.
- no pinned rule: required has only `IntegrationID: 0`, statuses include a bot; lookup is never called, nil error, AppID stays 0.
- pinned, status from App `ci[bot]` with matching Context: AppID set to lookup id for `ci`; lookup got slug `ci` (suffix trimmed).
- pinned, status from user (Creator `alice`, no `[bot]`): AppID stays 0, lookup not called.
- pinned, Creator exactly `[bot]` (empty slug): skipped, lookup not called.
- pinned context, but status Context differs (unpinned): AppID stays 0, lookup not called.
- lookup error: returns non-nil error that wraps the lookup error (`errors.Is`) and contains `resolve app <slug>`.
- mixed statuses: only the pinned bot statuses are resolved; the others are untouched.
Command: `make lint test` (or `go test ./internal/prgate/`). Coverage of `ResolveApps` should reach all statements.

### Risk
Low. Test-only change; no public interface, protected path, migration or concurrency involved.

### Size
S (about 90 changed lines). Files: `internal/prgate/checks_test.go`.
