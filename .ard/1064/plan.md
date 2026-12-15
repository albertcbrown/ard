# Plan for #1064

## Implementation

### Steps
1. `internal/state/scannerdb/db.go` `Open` (lines 66, 70): replace the bare `db.Close()` on the two error paths with `_ = db.Close() // best effort; the original error is returned`. The open error is the one that matters, and errcheck accepts an explicit discard.
2. `internal/state/scannerdb/findings.go` `queryFindings` (line 74) and the suppressions query (line 127), and `internal/state/scannerdb/runs.go` `Runs` (line 83): change each `defer rows.Close()` to `defer func() { _ = rows.Close() }()`. Read errors are reported by `rows.Err()`, which these functions already check, so a close error adds nothing. Behaviour is unchanged.
3. `internal/state/scannerdb/db_test.go`: fix each unchecked Close the same way.
   - `t.Cleanup(func() { d.Close() })` (36) becomes `t.Cleanup(func() { if err := d.Close(); err != nil { t.Errorf("close: %v", err) } })`.
   - Plain `defer x.Close()` lines (51, 91, 227, 232, 275, 293, 300, 410) become `defer func() { _ = x.Close() }()`. Use the checked `t.Errorf` form for the `*DB` handles (d, db, other, r2, r) where Close is part of what the test covers.
   - Lines 345 (`d.Close()` inside a loop or subtest) and 404 (`raw.Close()`) get the same treatment. Use `require`-style `t.Fatalf` if the surrounding code needs the close to succeed first (for example before reopening the file).
   - Check the real line numbers before editing, because the scanner's numbers may have drifted.
4. Run `gofmt`, then `make lint test`. Check that no errcheck finding is left in `internal/state/scannerdb`.

### Network inputs
None.

### Test plan
- No new tests. This change does not alter behaviour.
- Run `go test ./internal/state/scannerdb/...`, then `make lint test`.
- Edge case: the Open error paths still return the original error (existing tests cover migrate and open failures).
- Failure case: a Close error in a test cleanup now fails the test. If one shows up, treat it as a real finding and do not discard it.

### Risk
Low. One package and no public interface changes. There is no migration, concurrency or security-sensitive code, and none of the files are in a protected path.

### Size
S. Files touched: `internal/state/scannerdb/db.go`, `findings.go`, `runs.go` and `db_test.go`, about 30 changed lines.
