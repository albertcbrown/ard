---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change discards the return values of the three flagged `fmt.Fprintf` calls with `_, _ =`. That is the minimal fix for the errcheck finding and does not change behaviour. Approved.

## Checks
- Lint: `golangci-lint run ./internal/labels/...` reports 0 issues.
- Build: `go build ./internal/labels/...` succeeds.
- Diff coverage: skipped; the change only adds blank assignments and no new logic.
