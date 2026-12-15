---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change checks the two unchecked errors the issue lists, in test code only, and matches the issue. Approved.

## Checks
- Lint: `golangci-lint run ./internal/snapshot/...` reports 0 issues.
- `go vet ./internal/snapshot/` is clean.
- Diff coverage: skipped. The change touches only test code and adds no production lines.
