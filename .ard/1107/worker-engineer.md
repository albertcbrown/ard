---
role: engineer
status: done
attempt: 1
---
Applies De Morgan's law to a negated OR condition in a timefmt test, clearing the staticcheck QF1001 finding. Logic is unchanged.

## Changes
- internal/timefmt/timefmt_test.go: `TestLogReplaceAttr` condition rewritten as `(!A && !B)`.

## Testing
Ran `go test ./internal/timefmt/`; gofmt reports nothing.

## Open issues
None.
