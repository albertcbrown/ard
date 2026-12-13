# Plan for #914

## Implementation

### Steps
1. `internal/closeout/fetched.go` (VerifyFetched, ~line 33): replace `defer root.Close()` with `defer func() { _ = root.Close() }()`. The root is read-only and the result is already computed, so a close error is not actionable.
2. `internal/closeout/fetched.go` (hashLanded, ~line 62): replace `defer f.Close()` with `defer func() { _ = f.Close() }()`, for the same reason (read-only file).
3. `internal/closeout/fetched_test.go` (TestVerifyFetched, lines 17-18): check the errors, matching the existing WriteFile style: `if err := os.Mkdir(filepath.Join(dir, "d"), 0o755); err != nil { t.Fatal(err) }` and the same for `os.Symlink("a.txt", filepath.Join(dir, "link"))`.

### Network inputs
None.

### Test plan
- Existing `TestVerifyFetched` cases (computed, matching, mismatch, missing, dir, symlink, escape) in `internal/closeout/fetched_test.go` must still pass: `go test ./internal/closeout/`.
- Run `make lint` and confirm the four errcheck findings are gone.
- Failure case: Mkdir or Symlink failing now fails the test. On a platform without symlink support the test would fail instead of passing silently, which is acceptable.

### Risk
Low. There is no behaviour change, no public interface, no protected paths, and no concurrency or security-sensitive logic beyond the existing code.

### Size
S, about 10 changed lines. Files: `internal/closeout/fetched.go` and `internal/closeout/fetched_test.go`.
