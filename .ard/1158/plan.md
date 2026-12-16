# Plan for #1158

## Implementation

### Steps
1. In `internal/costblock/costblock_test.go` (existing, package `costblock`), add `TestLocate` (table-driven) calling `Locate(body string) (sepStart, start, end int, ok bool)` by name, using the existing `Begin` and `End` constants. Reason: the scanner needs a test naming `Locate` that executes its statements (10 of 11 run today; the missing one is the `s < 0` return).
2. In the same file, add `TestValidRow` (table-driven) calling `ValidRow(r Row) bool` by name. Reason: same, for `ValidRow`.
3. No production code changes.

### Network inputs
None.

### Test plan
File: `internal/costblock/costblock_test.go`. Command: `go test ./internal/costblock/` (full check: `go test -coverpkg=./... ./...`).

TestLocate cases (input body -> expected):
- no markers, "plain" -> ok=false.
- End only -> ok=false.
- Begin only (no End) -> ok=false.
- End before Begin ("End...Begin") -> ok=false (no Begin before the last End; covers the `s < 0` branch).
- "text\n\n"+Begin+"x"+End -> ok, sepStart=len("text"), start=len("text\n\n"), end=len(body).
- "text\r\n\r\n"+Begin+End -> sepStart=start-4.
- "text\n"+Begin+End (single newline) -> sepStart==start.
- Begin at index 0 -> sepStart==start==0.
- Two regions -> the last End and the last Begin before it are used.
- Trailing text after End -> end is just past End.

TestValidRow cases:
- {Stage:"triage"|"worker"|"review", Role:"engineer"} -> true.
- Role "a" and a 31-char role -> true; 32-char role -> false.
- Stage "" or "deploy" or "Triage" -> false.
- Role "", "Engineer", "-x", "a b", "a|b", "a\nb" -> false.

### Risk
Low. Test-only change, no production code, no protected paths, no interfaces, migrations or concurrency.

### Size
S (about 80 changed lines). Files: `internal/costblock/costblock_test.go`.
