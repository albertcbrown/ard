# Plan for #1144

## Implementation

### Steps
1. `internal/executor/kube/kube_test.go` line 72: change `http.Error(w, "no", 401)` to `http.Error(w, "no", http.StatusUnauthorized)`. `net/http` is already imported, so no import change. This silences staticcheck ST1013 with no behaviour change (the constant equals 401).

### Network inputs
None.

### Test plan
- Existing tests in `internal/executor/kube` must still pass: `go test ./internal/executor/kube/...`, then `make lint test`.
- Expected: no ST1013 finding for kube_test.go. No new cases are needed (edge and failure cases are unchanged).

### Risk
Low. Test-only, one line, no protected paths or public interfaces.

### Size
S. Files touched: `internal/executor/kube/kube_test.go`.
