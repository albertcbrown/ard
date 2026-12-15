---
role: engineer
status: done
attempt: 1
---
Rewrites one negated boolean in a config test with De Morgan's law so staticcheck QF1001 no longer fires. No behaviour change.

## Changes
- internal/config/network_test.go: the `want` expression in `TestNetworkDefaultAndOverride` now uses `!=` and `||`/`&&` instead of `!(...)`.

## Testing
Ran `go test ./internal/config`: passes. gofmt reports nothing. golangci-lint reports no finding for network_test.go.

## Open issues
None.
