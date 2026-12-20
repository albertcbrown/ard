---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/scanner/pipeline_test.go"
    line: 804
    severity: high
    blocking: true
    message: |
      The test plan case "a run that fails before grouping records NULL" was not written.
      The new `grouped` flag in `record` (pipeline.go:185) is what keeps pre-grouping runs NULL. Only the backpressure and global-cap drops are checked, and both return before the scan.
      Add a case where the engine fails (`scan_failed`, `timeout` or a guard trip) and assert `Created == nil && Held == nil`. That is the path where the flag matters.
  - file: "internal/ui/scanner_layout_test.go"
    line: 1074
    severity: medium
    message: |
      The "skipped does not clear" case is identical to "full at 80": same outcome, same input.
      The UI cannot see unrecorded outcomes, so as written it proves nothing about acceptance criterion 2.
      Either drop it or test the source: `ScannerLast` returns the newest recorded run, and an unrecorded skip leaves it unchanged.
  - file: "internal/ui/scannerpage_test.go"
    line: 1276
    severity: medium
    message: |
      The "escapes cleaned" case sets `f.Name`, which `scannerHeldLines` never reads, so it cannot fail.
      Plan step 11 and acceptance criterion 9 ask for escape-sequence cleaning of new strings. Held, Filed and Backlog contain only numbers and times, so the real risk is the scanner name and issue titles in the existing rows.
      Make the test cover a field that is actually drawn, or remove it.
  - file: "internal/ui/dashboard.go"
    line: 750
    severity: low
    message: |
      The plan's edge cases are untested: `max_open` of 0 (shows `-`), a very large `max_open` (cut by `Trunc`), and an open count above `max_open`.
      The code handles them. Add one table row for each.
---
The change matches the issue's design. The migration, the pipeline recording, the snapshot, the open column and `full`/`cap` marker, the scanner page lines and the docs are all there, and the targeted tests pass. It needs changes because the plan's "fails before grouping records NULL" pipeline test is missing, and two UI tests cannot fail.

## Checks
- `go build ./...` and `go test` on scanner, servecmd, snapshot, scannerdb and ui: all pass.
- `make lint`: `go vet ./...` stops with a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file the change did not touch, so the gofmt step did not run. No problems were reported on the changed files.
- Diff coverage: no coverage profile was run. By inspection, `SyntheticOpen` and `mirrorScope`'s dry-run branch have no direct test. `TestScannerViewOpenCount` covers the equivalent snapshot path with a fake source.
- Golden files were not read line by line. They are regenerated, and the golden tests pass.
