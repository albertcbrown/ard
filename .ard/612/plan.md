# Plan for #612

## Implementation

### Steps
1. In `internal/servecmd/reaping_test.go`, `TestSharedParts` (lines 58-63): replace each self-comparison with two variables, so staticcheck SA4000 no longer fires and the check still compares two separate calls:
   - `c1, c2 := w.closer(), w.closer(); if c1 != c2 { t.Error("closer is not shared") }`
   - `m1, m2 := w.mainCommitter(), w.mainCommitter(); b1, b2 := w.branchCommitter(), w.branchCommitter(); if m1 != m2 || b1 != b2 { t.Error("committers are not shared") }`
   Keep the error messages. Production code is unchanged.

### Network inputs
None.

### Test plan
- Existing `TestSharedParts` in `internal/servecmd/reaping_test.go`: the same inputs and expected results (all instances shared, no error).
- Run `go test ./internal/servecmd -run TestSharedParts`, then `make lint test`.
- Edge case: the comparison is still between two separate calls, so a non-memoized accessor would still fail the test.

### Risk
Low. Test-only change, no protected paths, no public interfaces.

### Size
S. Files touched: `internal/servecmd/reaping_test.go`.
