---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds tests for Unavailable.Scan, InlineCode and Snapshot.Sorted, which are the three findings in the issue. The tests pass and the change touches no production code. Approved.

## Checks
- Tests: `go test ./internal/scanner -run 'TestUnavailableScan|TestInlineCode|TestSnapshotSorted'` passes.
- Lint: `make lint` printed one parse error, in `internal/roles/testdata/docs/skips/src/_x.go`. The change does not touch that file, so I ignored it. It reported nothing on the changed files.
- Diff coverage: not measured. The tests call all three target functions directly, and Unavailable.Scan is also exercised through Engines.Scan.
