# Plan for #834

## Implementation

### Steps
1. `internal/effects/dryrun.go:274`: change `fmt.Fprintf(h, ...)` to `_, _ = fmt.Fprintf(h, ...)`, with a short comment that a hash.Hash write never returns an error. No behaviour change.
2. `internal/effects/ledger.go:63,68` (the open/trim/repair helper that returns `f, next, nil`): on the error paths the function already returns a more useful error (trim or repair failure), so discard the close error explicitly: `_ = f.Close()`. Returned errors and caller behaviour stay the same.
3. `internal/effects/ledger.go:137` (`Issues`, read-only `defer f.Close()`): change to `defer func() { _ = f.Close() }()`. Closing a read-only file cannot lose data. Decision: no change to returned errors in either place.
4. `internal/effects/approve_test.go:98`: `defer d.Close()` becomes `defer func() { _ = d.Close() }()` (or `t.Cleanup` with the same discard) to match the file's helpers.
5. `internal/effects/effects_test.go`, lines 294, 299, 309, 320, 331, 611 (`d.Close()`): replace with `if err := d.Close(); err != nil { t.Fatal(err) }`, since a failed close of the ledger in these tests would hide a lost write. Line 358 is a `defer d.Close()` (not in the findings list if already reported): use `defer func() { _ = d.Close() }()` only if the linter flags it.
6. `effects_test.go:322-323`: check `f.WriteString(...)` and `f.Close()` and `t.Fatal` on error. Also check the error from `os.OpenFile` at line 321 (currently `f, _ :=`).
7. `effects_test.go:342` and `:514`: wrap `os.WriteFile` in `if err := ...; err != nil { t.Fatal(err) }`, as lines 130 and 251 already do.
8. Run `make lint test`; fix anything else errcheck reports in the package. Do not add `//nolint` or change `.golangci` config.

### Network inputs
None.

### Test plan
- No new cases. This is a lint cleanup, so the existing tests in `internal/effects` (including "counter resumes" and "truncated tail tolerated and repaired" in `effects_test.go`) must still pass unchanged.
- Command: `go test ./internal/effects/...`, then `make lint test`.
- Failure cases: a setup error in a test now fails it instead of being ignored. Confirm that none of the existing tests trip on a Close error, which would show an earlier hidden problem.

### Risk
Low. Production changes are three explicit discards that keep the current behaviour. No public interface, migration, protected path or concurrency change. The ledger is append-only effects state, so the production changes were kept no-ops on purpose.

### Size
S. Files: `internal/effects/dryrun.go`, `internal/effects/ledger.go`, `internal/effects/approve_test.go`, `internal/effects/effects_test.go`. No overlap with #832 or #833, which are in other packages.
