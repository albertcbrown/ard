# Plan for #1315

## Implementation

### Steps
1. In `internal/scanner/synthetic_open_test.go` line 40, change the cleanup to `t.Cleanup(func() {
	if err := db.Close(); err != nil {
		t.Errorf("close db: %v", err)
	}
})`. This checks the error, so errcheck stops reporting it.
2. Make the same change at line 86 (the second `db.Close()` cleanup).
3. Run `gofmt -l internal/scanner`, `go test ./internal/scanner/`, then `make lint`.

### Network inputs
None.

### Test plan
- Existing tests in `internal/scanner/synthetic_open_test.go` must still pass: `go test ./internal/scanner/`.
- `make lint` reports no errcheck finding for this file.
- Edge case: if Close returns an error in cleanup, the test is marked failed (intended).

### Risk
Low. Test-only change, no protected paths, no public interfaces.

### Size
S. Files touched: `internal/scanner/synthetic_open_test.go`.
