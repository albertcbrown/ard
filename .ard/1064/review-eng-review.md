---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change silences every errcheck finding listed in the issue. It discards `Close` errors explicitly in the error paths and deferred closes, and the shared `newDB` test cleanup now checks the error. No behaviour changes and the tests pass.

## Checks
- Lint: `golangci-lint run ./internal/state/scannerdb/...` reports 0 issues.
- Tests: `go build`, `go vet` and `go test ./internal/state/scannerdb/` all pass.
- Diff coverage: skipped. The change adds no new logic, only explicit discards of `Close` errors and one error check in test cleanup.
