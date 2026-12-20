# Plan for #1287

## Implementation

### Steps
1. Add new file `internal/scanner/synthetic_open_test.go` (package `scanner`; a separate file so it does not conflict with #1251's edits to `pipeline_test.go`). Add `TestSyntheticOpen`, table-driven. Open a real store as `newHarness` does: `scannerdb.Open(tctx(t), t.TempDir(), "cve", scannerdb.Options{})` with `t.Cleanup(db.Close)`, then seed it with `db.Replace(ctx, []scannerdb.Finding{...}, nil)`. Call `SyntheticOpen(ctx, db)`. Reuse the existing helpers `tctx` and `quiet`. A finding needs Fingerprint, Issue, Status, Severity, Group, FirstSeen, LastSeen and LastSHA (see `scannerdb.Finding`, `internal/state/scannerdb/findings.go`).
2. In the same file add `TestSyntheticOpenStoreError`: wrap the store in a small new type `errStore{Store}` whose `Findings` returns an error. Assert `SyntheticOpen` returns `0` and that error (the `loadSnapshot` error path, `internal/scanner/store.go:42`). Optionally add a second case where `Suppressions` fails.
3. Add `TestFirstLine` to `internal/scanner/failing_test.go` (or the same new file), table-driven, calling `FirstLine` by name.

### Network inputs
None.

### Test plan
Command: `go test ./internal/scanner/...`, then `make lint test`.
TestSyntheticOpen cases (file `internal/scanner/synthetic_open_test.go`):
- empty store: 0.
- two open rows on issue -1, one gone row on issue -2: 2 (the count is of distinct synthetic issues, by `len(syntheticOpen())`).
- fixed row on issue -3: not counted.
- real issue (Issue > 0) open: not counted.
- mix of the above: only the open or gone negative issues count.
TestSyntheticOpenStoreError: Findings error is returned with count 0.
TestFirstLine cases:
- "" -> "".
- "  a\nb  " -> "a" (trimmed, first line).
- "a\r\nb" -> "a".
- "a\x07b\x7f" -> "ab" (control chars removed).
- a string of 300 "é" -> 200 runes (cap counts runes, not bytes).
- "only" -> "only".
- whitespace-only -> "".

### Risk
Low. Tests only; no production code or protected paths change. Possible textual overlap with #1251 on `internal/scanner/` is avoided by the new file.

### Size
S (about 100 changed lines). Files: `internal/scanner/synthetic_open_test.go` (new), `internal/scanner/failing_test.go` (optional, if `TestFirstLine` is placed there).
