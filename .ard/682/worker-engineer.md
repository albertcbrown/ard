---
role: engineer
status: done
attempt: 1
---
Adds unit tests that name and run Unavailable.Scan, InlineCode and Snapshot.Sorted in internal/scanner, so the missing-tests findings are covered. No production code changed.

## Changes
- internal/scanner/engines_test.go: TestUnavailableScan (error returned with zero result, nil Err, and routed through Engines.Scan).
- internal/scanner/marker_test.go: table-driven TestInlineCode.
- internal/scanner/snapshot_test.go (new): TestSnapshotSorted, with unsorted and empty snapshots.

## Testing
Ran `go test ./internal/scanner/`; all pass. gofmt and go vet are clean. I did not run `make lint test` or the coverpkg measurement.

## Open issues
- The plan's expected InlineCode outputs for the empty string (" `` " with a space) were wrong; the function returns "``". Tests assert the real behaviour.
