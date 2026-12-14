# Plan for #1044

## Implementation

### Steps
1. `internal/redact/gitleaks.go`: line 63 `defer os.RemoveAll(dir)` becomes `defer func() { _ = os.RemoveAll(dir) }()` (best-effort temp cleanup). Line 74 `f.Close()` in the io.Copy error path becomes `_ = f.Close()` (the copy error is already returned).
2. `internal/redact/redact.go`, `Log`:
   - line 93 `defer in.Close()` becomes `defer func() { _ = in.Close() }()` (read-only handle).
   - the `!renamed` cleanup defer (about line 102): `_ = tmp.Close()` and `_ = os.Remove(tmpName)`.
   - the `!ok` cleanup defer (about line 149): `_ = os.Remove(dst)`.
   - line 160 `f.Close()` after `capReader` on the read-only file: `_ = f.Close()`.
   - The write-side `tmp.Close()` before the rename already returns its error; leave it as is.
3. `internal/redact/redact.go`, `piiPass`: on the error path use `_ = next.Close()` and `_ = os.Remove(next.Name())`. On success use `_ = cur.Close()` and `_ = os.Remove(old)`. Both are cleanup of the old, already-flushed temp file, and the new one is swapped in. Add a short comment on each `_ =` saying why it is discarded.
4. `internal/redact/pii_test.go`: line 99 `sec.Add("tok", tok)` becomes `if err := sec.Add("tok", tok); err != nil { t.Fatal(err) }`. Lines 107 and 144 wrap `os.WriteFile` in `if err := ...; err != nil { t.Fatal(err) }`.
5. `internal/redact/redact_test.go`: line 254 `defer os.Chmod(ro, 0o700)` becomes `defer func() { _ = os.Chmod(ro, 0o700) }()` (best-effort restore so TempDir cleanup works). Line 256 `f.Close()` becomes `_ = f.Close()` (probe file). Line 318 `f.Close()` after the large write becomes `if err := f.Close(); err != nil { t.Fatal(err) }`.
6. Run `make lint test`, and confirm that `golangci-lint run ./internal/redact/...` has no errcheck findings.

### Network inputs
None.

### Test plan
- No new cases. The existing tests in `internal/redact` (`TestRedactorPII`, the read-only directory test, the large-file test and the gitleaks tests) must still pass unchanged. Command: `go test ./internal/redact/... && make lint test`.
- Edge: the read-only-directory test must still skip or fail as before. The fixes only add checks on setup calls, which should succeed.
- Failure: if `sec.Add` or `os.WriteFile` fails in a test, the test now fails with that error.

### Risk
Low. Behaviour is unchanged; only cleanup paths are made explicit and test setup is checked. There are no protected paths, public interfaces, migrations or concurrency changes. This is security-adjacent code (redaction), so keep the write-side Close and Sync error returns intact.

### Size
S. Files: internal/redact/gitleaks.go, internal/redact/redact.go, internal/redact/pii_test.go, internal/redact/redact_test.go.
