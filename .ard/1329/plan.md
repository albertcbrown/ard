# Plan for #1329

## Implementation

### Steps
1. Add `internal/triagelevel/area_test.go` (new, `package triagelevel`, stdlib `testing` only). No production code changes. A separate file is used so it cannot collide with #1328, which creates `internal/triagelevel/triagelevel_test.go`. If that file already exists on main and the worker prefers one file, add the test there instead; do not overwrite it.
2. `TestValidArea` (table-driven, calls `ValidArea` by name):
   - every entry of `Areas` returns true (loop over the slice, so the test follows the vocabulary);
   - false for "", "Security" (wrong case), "data_loss", " security" (whitespace), "unknown".
3. Add a guard that `len(Areas) <= MaxAreas` is not needed; keep the test to `ValidArea`.

### Network inputs
None.

### Test plan
- `TestValidArea` in `internal/triagelevel/area_test.go`: each literal in `Areas` → true; "", "Security", "data_loss", " security", "unknown" → false.
- Run: `go test ./internal/triagelevel/`, then `make lint test`.
- The scanner measures with `go test -coverpkg=./... ./...`; the test names `ValidArea` and executes its statement.

### Risk
Low. Test-only change; no public interface, protected path, migration or concurrency involved.

### Size
S. Files touched: `internal/triagelevel/area_test.go` (new).
