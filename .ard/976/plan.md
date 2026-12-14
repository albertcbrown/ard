# Plan for #976

## Implementation

### Steps
1. `internal/gitx/snapshot.go`, `Snapshot` (lines ~88-102): the four `s.Close()` calls on error paths become `_ = s.Close()`. The original error is the one to return; a cleanup failure of RemoveAll on a temp dir must not mask it.
2. `internal/gitx/snapshot.go`, `checkLimits` (line ~299): `defer root.Close()` becomes `defer func() { _ = root.Close() }()`. The root is read-only (stat/walk), so a close error carries no data-loss risk.
3. `internal/gitx/local.go`, `ChangedSince` (line ~415): change to a named-return form so a Close error is surfaced when the call otherwise succeeded: `func (g *Git) ChangedSince(...) (changes []PathChange, err error)`, then `defer func() { if cerr := s.Close(); cerr != nil && err == nil { err = fmt.Errorf("gitx: changed since: close snapshot: %w", cerr) } }()`. Take care with `s, err := g.Snapshot(...)`: use `=` or a distinct variable so the named return is not shadowed.
4. `internal/gitx/local.go`, export function (line ~596): `defer root.Close()` becomes `defer func() { _ = root.Close() }()` (read side, files are closed and checked in `writeExported`).
5. `internal/gitx/local.go`, `writeExported` (lines ~631, 635): the two `f.Close()` calls on failure paths become `_ = f.Close()`; the final `return f.Close()` already checks.
6. `internal/gitx/checkout_test.go` lines 37-38: wrap `os.MkdirAll` and `os.WriteFile` in `if err := ...; err != nil { t.Fatal(err) }`.
7. `internal/gitx/inspect_test.go`: line 215 `f.Close()` becomes `if err := f.Close(); err != nil { t.Fatal(err) }`. The `defer s.Close()` at lines 80, 133, 183, 237 become `defer func() { _ = s.Close() }()` or `t.Cleanup(func() { _ = s.Close() })`. Lines 357 and 385 (`s.Close()`): line 357 should check and `t.Fatal` (the test inspects the removal afterwards); line 385 is inside a helper returning error, so use `if cerr := s.Close(); err == nil { err = cerr }` style with a named result or `_ =`.
8. Run `make fmt lint test`; confirm golangci-lint reports nothing for `internal/gitx`.

### Network inputs
None.

### Test plan
- Existing tests in `internal/gitx` (`go test ./internal/gitx/...`, or `make test`) must pass unchanged in behaviour.
- New case in `internal/gitx/local_test.go` or `inspect_test.go` (new): `ChangedSince` still returns the changes and nil error on the normal path (covered by existing tests; confirm).
- Edge: Close failure on `ChangedSince` after a successful `Changed` returns a wrapped error. Hard to force with RemoveAll; optional, skip unless a simple seam exists (e.g. a read-only parent dir of the temp dir is not practical). Do not add a test seam solely for this.
- Failure: error-path `Snapshot` still returns the original error, not the cleanup error (existing limit tests).
- Command: `make lint test`.

### Risk
Low. Behaviour unchanged except `ChangedSince` can now report a temp-dir cleanup failure. No protected paths, public signatures unchanged (named results only), no migrations or concurrency changes.

### Size
S. Files: internal/gitx/snapshot.go, internal/gitx/local.go, internal/gitx/checkout_test.go, internal/gitx/inspect_test.go.
