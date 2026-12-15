# Plan for #1149

## Implementation

### Steps
1. `internal/controller/approvals.go`: delete the unused helper `hasStage(ls []string, s labels.Stage) bool` (lines 111-118, with the blank line after it). A repo-wide search finds no callers, including in tests and docs. The `labels` import stays: `Owners` and other code in the file still use it. No other imports change.
2. Run `make fmt lint test` and confirm the `unused` finding is gone and nothing else broke.

### Network inputs
None.

### Test plan
- No new tests: this is dead-code removal with no behaviour change.
- Command: `make lint test`. `go build ./...` must pass, which shows no hidden caller exists.
- Failure case: if the build fails on an undefined `hasStage`, a caller exists and the plan needs revisiting.

### Risk
Low. The function is unexported and unreferenced. `internal/controller/approvals.go` is not a protected path, and the change touches no interfaces, migrations, security code or concurrency.

### Size
S (about 9 lines removed). File touched: `internal/controller/approvals.go`.
