# Plan for #1426

## Implementation

### Steps
1. Add new file `internal/worker/pr_test.go` (`package worker`, as the other tests in the directory) with a table-driven `TestQuoteEach` that calls the unexported `quoteEach(paths []string) []string` from `internal/worker/pr.go:124`. No production code changes. Reason: the function has 0 of 4 statements covered.
2. Cases (see Test plan), compared with `reflect.DeepEqual` or `slices.Equal`.
3. Run `go test ./internal/worker/ -run TestQuoteEach -cover`, then `make lint test`.

### Network inputs
None.

### Test plan
File: `internal/worker/pr_test.go`, test `TestQuoteEach`. Command: `go test ./internal/worker/ -run TestQuoteEach` and `make lint test`.
- nil input: `nil` gives an empty, non-nil slice of length 0.
- empty slice: `[]string{}` gives an empty slice.
- single plain path: `a/b.go` gives ``"`a/b.go`"``.
- several paths: order is kept, each is quoted.
- embedded backquotes: ``a`b`.go`` gives ``"`ab.go`"``.
- collapsed whitespace: `"  a   b\tc "` gives ``"`a b c`"``.
- empty or whitespace-only string: gives ``"``"`` (two backquotes).

### Risk
Low. Test-only change, no protected paths, no public interface, no concurrency.

### Size
S. Files touched: `internal/worker/pr_test.go` (new), about 45 lines.
