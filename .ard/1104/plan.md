# Plan for #1104

## Implementation

### Steps
1. `internal/config/network_test.go`, `TestNetworkDefaultAndOverride` (line 11): replace the negated expression with its De Morgan form, so staticcheck QF1001 no longer fires:
   `want := (r.Kind != KindScanner || r.Name != "cve") && (r.Kind != KindTriage || r.Name != "lead") && (r.Kind != KindWorker || r.Name != "engineer")`
   Reason: same truth table, no `!(...)`. No behaviour change; test-only.
2. Run `make lint test` (or `golangci-lint run ./internal/config/...` and `go test ./internal/config/`).

### Network inputs
None.

### Test plan
- Existing `TestNetworkDefaultAndOverride` in internal/config/network_test.go: roles cve/scanner, lead/triage and engineer/worker expect network false, all others true. It must pass unchanged.
- Command: `go test ./internal/config/`, then `make lint` to confirm QF1001 is gone for this file.
- Edge: do not touch the QF1002 finding (#1109), which is in the same package.

### Risk
Low. Test-only edit, no protected paths, interfaces or migrations. Possible merge conflict with #1109 if it edits the same file.

### Size
S, one line changed in internal/config/network_test.go.
