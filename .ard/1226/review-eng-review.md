---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/servecmd/scannerinfo.go"
    line: 252
    severity: low
    message: |
      `mirrorScope` repeats the counting logic of `Taker.scannerOpenCounts` in internal/snapshot/snapshot.go (open, non-PR, scanner label, plus dry-run synthetic count). Two copies can drift apart. Consider one shared helper. `SyntheticOpen` and the dry-run branch of `mirrorScope` have no direct test.
---
The change follows plan.md: migration, NULL-safe recording in the pipeline, snapshot fields, `open` column with `full`/`cap` marker, scanner page lines and docs are all present. All findings from the previous round are fixed, and the targeted tests pass.

## Checks
- `go build ./...` passes. `go test` on scanner, servecmd, snapshot, scannerdb and ui all pass.
- Lint: `make lint` was not re-run. `gofmt -l internal/` reports only `internal/roles/testdata/docs/skips/src/_x.go`, a parse error in a file the change did not touch. No problems on changed files.
- Diff coverage: no profile was run. By inspection, only `SyntheticOpen` and the dry-run branch of `mirrorScope` are not directly tested.

## Previous findings
- internal/scanner/pipeline_test.go (fails before grouping records NULL): resolved. `TestRunFailedBeforeGroupingRecordsNullCounts` covers `scan_failed` and `timeout`.
- internal/ui/scanner_layout_test.go (duplicate "skipped" case): resolved. The case is gone.
- internal/ui/scannerpage_test.go ("escapes cleaned" could not fail): resolved. `TestScannerRunLinesCleanOutcome` cleans a field that is drawn.
- internal/ui/dashboard.go (edge cases untested): resolved. `TestScannerRowOpenEdgeCases` covers zero, huge and above-max values.
