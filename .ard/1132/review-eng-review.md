---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change converts two tagless switches to tagged switches, which is behaviour-preserving and removes both QF1002 findings from the issue. Approved.

## Checks
- Build/vet: `go build` and `go vet ./internal/ui/` pass.
- Lint: `golangci-lint run ./internal/ui/...` reports no QF1002. It reports 2 `unused` issues (for example `logview.go` `resetX`). The change did not touch those lines.
- Diff coverage: skipped; the rewrite is mechanical and adds no new logic.
