---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change drops the redundant embedded `Fake` selector in `racer.GetIssue`, which is what QF1008 asks for. It is behaviour-neutral, and `racer` embeds `*fake.Fake` directly, so the promoted `AddLabels` is the same method. Approved.

## Checks
- Lint: `golangci-lint run ./internal/scanner/stale/` reported 0 issues, so QF1008 is gone.
- Tests: `go test ./internal/scanner/stale/` passed.
- Diff coverage: skipped. The change edits one existing line in a test and adds no new code.
