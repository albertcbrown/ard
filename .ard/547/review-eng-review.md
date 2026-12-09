---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds one doc comment above `ScanError.Unwrap`, starting with the method name as the issue asks. It changes no behaviour and matches the plan. Approved.

## Checks
- Lint: no repository lint entry point was run; I used `gofmt -l internal/scanner` as a fallback, which reported nothing.
- Build: `go build ./internal/scanner` passes.
- Diff coverage: skipped; the change adds only a comment line.
