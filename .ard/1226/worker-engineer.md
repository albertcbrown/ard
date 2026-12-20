---
role: engineer
status: done
attempt: 1
---
Shows held scanners in the command center: a nullable migration records per-run created/held counts, the pipeline writes them, the snapshot and UI expose `open M/X` with a `full`/`cap` marker, and the scanner page gains Held, Filed and Backlog lines. Docs are updated.

## Changes
- scannerdb: migration 0004 adds nullable `created` and `held` columns; `Run` carries them.
- scanner pipeline: records counts only once grouping was reached (NULL otherwise); `SyntheticOpen` for dry-run.
- snapshot and servecmd: `LastOutcome`, `MaxOpen` and `Open` on `ScannerView`; held streak, created windows and backlog on the scanner page facts.
- ui: `open` column, `full`/`cap` marker, scanner page lines, help text, regenerated and new goldens.
- docs: proposal and command-center pages.

## Testing
Ran `go test ./internal/scanner ./internal/ui`; both pass, and gofmt is clean. Earlier rounds covered the other packages.

## Review findings
- internal/scanner/pipeline_test.go: fixed: added `TestRunFailedBeforeGroupingRecordsNullCounts` (scan_failed, timeout) asserting NULL created/held.
- internal/ui/scanner_layout_test.go: fixed: removed the duplicate "skipped does not clear" case. Unrecorded skips are invisible to the UI.
- internal/ui/scannerpage_test.go: fixed: removed the `f.Name` case, which could not fail. Added `TestScannerRunLinesCleanOutcome`, which checks that a drawn field (the run outcome) is cleaned.
- internal/ui/dashboard.go edge cases: fixed: added `TestScannerRowOpenEdgeCases` for max_open 0, a huge max_open, and open above max_open.

## Open issues
- `make lint` fails in `go vet` on an untouched testdata file (`internal/roles/testdata/docs/skips/src/_x.go`), as the reviewer reported.
