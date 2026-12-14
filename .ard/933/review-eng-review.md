---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change only discards unchecked error returns explicitly (`_ =` / `_, _ =`) at the sites the issue lists. It changes no behaviour, and each flagged file is covered. Approved.

## Checks
- Lint: `golangci-lint run ./internal/github/...` reports no errcheck findings. The one remaining finding is staticcheck ST1023 at transport.go:91, on a line this change did not touch.
- Build and vet: `go build` and `go vet ./internal/github/` are clean.
- Diff coverage: skipped. The edits only discard return values and add no new logic.
