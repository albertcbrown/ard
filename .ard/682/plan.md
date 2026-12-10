# Plan for #682

## Implementation

### Steps
1. `internal/scanner/engines_test.go`: add `TestUnavailableScan` (new). Build `Unavailable{Err: ErrExecutorUnsupported}`, call `Scan(context.Background(), &config.Resolved{}, llmRole("arch"), time.Time{})`; assert `errors.Is(err, ErrExecutorUnsupported)` and the returned `ScanResult` is the zero value. Add a second case with a nil `Err` (expects nil error). Reason: the existing tests name only Ready and never execute `Unavailable.Scan`; also add an `Engines{Agent: Unavailable{Err: ...}}.Scan` case on an LLM role so it runs through the router.
2. `internal/scanner/marker_test.go`: add table-driven `TestInlineCode` (new). Cases: plain text gives `` `abc` ``; backticks become apostrophes (``a`b`` -> `` `a'b` ``); newline, CR and tab collapse to spaces; `<!--` becomes `&lt;!--`, `-->` becomes `--&gt;`; empty string gives ` `` `. Reuse the file's existing test style.
3. `internal/scanner/snapshot_test.go`: new file, `package scanner`. Add `TestSnapshotSorted`: a Snapshot with Rows and Suppressions keyed by unsorted fingerprints (`scannerdb.Finding` / `scannerdb.Suppression`, field `Fingerprint`); assert both slices come back ordered by fingerprint. Add an empty-Snapshot case (zero-length, non-nil slices, no panic). The one uncovered statement is likely the empty-case or the sort comparator; both cases cover it.

### Network inputs
None.

### Test plan
- Command: `go test ./internal/scanner/ -run 'TestUnavailableScan|TestInlineCode|TestSnapshotSorted' -v`, then `make lint test`.
- Cases are listed in the steps. Failure case: Unavailable with an error returns it and runs nothing. Edge cases: empty snapshot, empty string, mixed control characters.
- Coverage check: `go test -coverpkg=./... ./...` should show the three functions fully run.

### Risk
Low. Tests only, no production code, no protected paths, no public interface change.

### Size
S. Files: internal/scanner/engines_test.go, internal/scanner/marker_test.go, internal/scanner/snapshot_test.go (new).
