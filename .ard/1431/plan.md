# Plan for #1431

## Implementation

### Steps
1. Add new file `internal/operator/writer_test.go` (package `operator`, same as `feed_test.go`). No production code changes. It holds two tests for the opError methods, which are unexported, so the test must be in-package.
   - `TestOpErrorWrapsCause`: build `cause := errors.New("disk full")` and `err := error(&opError{op: "append", err: cause})`. Check `err.Error() == "append: disk full"`, `errors.Is(err, cause)` is true, and `errors.Unwrap(err) == cause`. This runs both `Error` and `Unwrap` (writer.go:141-142).
   - `TestAppendFailureIsOpError`: `w, _, err := OpenWriter(t.TempDir(), 1<<20)`, then `w.Close()`, then `w.Append(Record{Text: "x"})`. The write to the closed file fails, so `Append` returns `&opError{op: "append"}`. Check `errors.As(err, &oe)`, `oe.op == "append"`, `errors.Is(err, os.ErrClosed)`, and that `err.Error()` starts with `"append: "`. This covers the real error path used by `Feed` (feed.go:291).
2. In the same file (or appended to `internal/operator/feed_test.go`, whichever is smaller), add `TestNeedsHumanAdded`, a table test that calls `NeedsHumanAdded` by name with `mirror.Event` values:
   - `Added: []string{labels.NeedsHuman}` gives true.
   - `Added: []string{"ard:p1"}` gives false.
   - an empty `Event{}` gives false.
   - `Added` with other labels plus `labels.NeedsHuman` gives true.
   Imports: `errors`, `os`, `testing`, `internal/labels`, `internal/mirror`.

### Network inputs
None.

### Test plan
Command: `go test ./internal/operator/` then `make lint test`.
- TestOpErrorWrapsCause: input `opError{"append", cause}`. Expect message `append: disk full`, and `errors.Is` and `errors.Unwrap` reach the cause. File: internal/operator/writer_test.go.
- TestAppendFailureIsOpError: input is an Append on a closed writer. Expect an `*opError` with op `append` that wraps `os.ErrClosed`. Same file.
- TestNeedsHumanAdded: the four cases above. Expect true, false, false, true. Same file.
- Edge case: nil `Added` slice returns false.
- Failure case: if closing the file does not make Write fail on some platform, fall back to the direct opError construction in the first test. The second test is additive.
- Check coverage afterwards: `go test -coverpkg=./... ./internal/operator/` should show the three functions executed.

### Risk
Low. Tests only, no production change, no protected paths, no public interface change.

### Size
S. Files touched: internal/operator/writer_test.go (new, about 50 lines).
