---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change only discards the unchecked Close and RemoveAll errors explicitly, covering all 14 errcheck findings in the issue with no behaviour change. Approved.

## Checks
- `go build`, `go vet` and `go test ./internal/worker/` pass.
- `golangci-lint run ./internal/worker/...` reports no errcheck findings. It reports two other issues (ineffassign at run.go:667 and unused `noWorkers` in loop.go:160) on lines the change did not touch.
- Diff coverage: skipped; the change adds no new logic. The `tmp := stage` copy keeps the original directory for removal, the same value the old defer captured.
