---
role: engineer
status: done
attempt: 1
---
Replaces `WriteString(fmt.Sprintf(...))` with `fmt.Fprintf` in a closeout test, fixing staticcheck QF1012. Output is identical.

## Changes
- internal/closeout/cause_test.go: `TestCauseFailedWithTail` now uses `fmt.Fprintf(&b, "step %02d\n", i)`.

## Testing
Ran `go test ./internal/closeout/`; it passes. I did not run the linter.

## Open issues
None.
