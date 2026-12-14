---
role: engineer
status: done
attempt: 1
---
Adds table-driven tests that call Summary and ResultSummary by name, so the scanner's missing-tests findings for internal/agent are covered. No production code changes.

## Changes
- internal/agent/display_test.go (new): TestSummary (short, exact, truncated, multi-line, CRLF, leading blanks, multibyte, empty) and TestResultSummary (empty, single, several lines, trailing newline, long line, long multi-line).

## Testing
Ran `go test ./internal/agent/ -cover`: pass. gofmt reports nothing. I did not run `make lint test`.

## Open issues
None.
