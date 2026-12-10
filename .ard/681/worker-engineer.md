---
role: engineer
status: done
attempt: 1
---
Adds tests for `Loop.TickTimeout` and `Loop.RequestRound` in the reviewfix package, so the scanner's two missing-test findings are covered. No production code changed.

## Changes
- `internal/reviewfix/loop_test.go`: `TestTickTimeout` (nil and non-nil config, 5m, plus a compile-time `controller.TickTimeouter` check); `TestRequestRound` with subtests for starting a round, the cap path, and a failed label removal.

## Testing
Ran `go test ./internal/reviewfix -run 'TestTickTimeout|TestRequestRound' -cover`, then the whole package, and `go vet`; all pass. I did not run `make lint test`.

## Open issues
None.
