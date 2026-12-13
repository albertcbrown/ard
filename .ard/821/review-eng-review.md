---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/state/store_test.go"
    line: 76
    severity: low
    message: |
      The `map[bool]int{...}[stage == "scanner"]` expression picks the issue number and is hard to read.
      A plain `issue := 3; if stage == "scanner" { issue = 0 }` would be clearer.
---
The change adds tests only, for the three methods the issue names (ScannerJobs, Tokens.Counted, CloseoutsOf). They pass and cover the cases that matter: filtering, ordering, limits and empty results. Approved.

## Checks
- Lint: `make lint` printed only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a fixture the change does not touch. Nothing was reported on the changed files.
- Diff coverage: `go test ./internal/state -run 'TestCloseoutsOf|TestScannerJobs|TestTokensCounted' -coverprofile` passes. Coverage is CloseoutsOf 84.6%, ScannerJobs 75.0% and Counted 100%. The uncovered lines are database error branches. All three tests call the methods by name, which is what the issue asks for.
