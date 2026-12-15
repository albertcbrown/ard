---
role: engineer
status: done
attempt: 1
---
Applies De Morgan's law to six boolean conditions in internal/ui so staticcheck QF1001 no longer reports them. Behaviour is unchanged.

## Changes
- dashboard_jobs.go, header.go, masterdetail.go: negated groups rewritten as equivalent plain conditions.
- detail_layout_test.go, logmarks_test.go, stages_test.go: the same rewrite in test conditions.

## Testing
`go test ./internal/ui/...` passes. `golangci-lint run ./internal/ui/...` reports no QF1001. No new tests were needed.

## Open issues
- The lint run still reports 7 other findings (5 staticcheck, 2 unused). They are outside this issue and I left them alone.
