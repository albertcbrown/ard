# Plan for #1025

## Implementation

### Steps
1. `internal/logtail/logtail.go`, `Write` line 34: replace `defer f.Close()` with `defer func() { _ = f.Close() }()`. The file is opened read-only, so a close error carries no data loss; the explicit discard satisfies errcheck.
2. Same file, lines 61 and 65: replace `os.Remove(tmp)` with `_ = os.Remove(tmp)`. This is best-effort cleanup on an error path; the original error (chmod/rename) is the one to return.
3. Same file, `Start`'s stop func, lines 107-108: replace both calls with `_ = os.Remove(src + Suffix)` and `_ = os.Remove(src + Suffix + ".tmp")`. stop has no error return and must stay idempotent; files that are already gone are expected.
4. Add a short comment on each group saying the discard is deliberate. No behaviour change, no new symbols.
5. Run `make lint test`.

### Network inputs
None.

### Test plan
- No new cases needed: the change is behaviour-neutral. Existing tests in `internal/logtail/logtail_test.go` must still pass (`go test ./internal/logtail/`, then `make lint test`).
- Failure case to confirm: `make lint` reports no errcheck findings for internal/logtail/logtail.go.

### Risk
Low. No public interface, migration, security-sensitive logic or concurrency change; no protected paths touched.

### Size
S. Files touched: internal/logtail/logtail.go.
