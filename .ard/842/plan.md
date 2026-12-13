# Plan for #842
## Implementation

### Steps
1. In `internal/timefmt/timefmt_test.go` (existing file), add a new table-less test `TestShortSec` after `TestFormatDST`. Reason: the scanner needs a test that calls `Zone.ShortSec` by name.
   - Use the existing helper `loc(t, name)`, which skips when tzdata is missing.
   - `at := time.Date(2026, 1, 2, 7, 30, 45, 0, time.UTC)`.
   - Cases: `Zone{Loc: loc(t, "America/Los_Angeles")}` gives `"23:30:45"` (no zone abbreviation); `Zone{Loc: loc(t, "Europe/Berlin")}` gives `"08:30:45"`; the zero `Zone{}` gives `"07:30:45"` (UTC fallback).
   - Add one case where the seconds are zero (`time.Date(2026, 1, 2, 7, 30, 0, 0, time.UTC)`, zero zone) and expect `"07:30:00"`, so the seconds are always shown.
   - Report mismatches with `t.Errorf("ShortSec = %q, want %q", got, want)`.
2. Run `go test ./internal/timefmt/` and then `make lint test`.

No production code changes.

### Network inputs
None.

### Test plan
- File: `internal/timefmt/timefmt_test.go`; command: `go test ./internal/timefmt/` (full: `make lint test`).
- `TestShortSec`: LA, 2026-01-02T07:30:45Z, expects `23:30:45`. Berlin, same input, expects `08:30:45`. Zero zone, same input, expects `07:30:45`. Zero zone, 07:30:00Z, expects `07:30:00`.
- Edge: `loc` calls `t.Skipf`, which skips the whole calling test. Put the zero-zone cases in their own test (or `t.Run` subtests), so they still run without tzdata.
- Failure cases: none; the method cannot fail.

### Risk
Low. It only adds a test, touches no protected paths (`.github/`, `.ard/config.yaml`, `.ard/scanners/`) and no public interface. Issues 840 and 841 edit the same test file, so a rebase may be needed. Append to the end of the file and keep the test self-contained to keep conflicts trivial.

### Size
S (about 20 changed lines). Files: `internal/timefmt/timefmt_test.go`.
