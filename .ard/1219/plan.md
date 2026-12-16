# Plan for #1219

## Implementation

### Steps
1. In `internal/scanner/harness_test.go`, delete the method `func (h *harness) openIssues() []github.Issue` (about lines 192-199, including its blank separator line). Nothing calls it: the only other `openIssues` is `(*Pipeline).openIssues` in `internal/scanner/pipeline.go`, which stays. Deleting it is the smallest fix and a new test would only exist to use the helper. If `github.StateOpen` or other imports become unused in the file, remove them (`go vet` will say).
2. Run `make lint test`.

### Network inputs
None.

### Test plan
- No new tests. Run `go test ./internal/scanner/...` and then `make lint test`; the `unused` finding for `(*harness).openIssues` must be gone and no new findings appear.

### Risk
Low. Test-only deletion of an uncalled helper. No protected paths, public interfaces, migrations or concurrency.

### Size
S. One file: `internal/scanner/harness_test.go` (about 9 lines removed).
