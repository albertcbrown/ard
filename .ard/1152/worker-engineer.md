---
role: engineer
status: done
attempt: 1
---
Adds unit tests that call HeadLines, PlainOrMalformed and ResultPreview by name, including HeadLines' empty-input branch, so the missing-tests findings are resolved. No production code changed.

## Changes
- internal/agent/display_test.go: table-driven TestPlainOrMalformed, TestHeadLines and TestResultPreview covering plain/malformed/CRLF/empty input, truncation, exact-n, and empty/blank bodies.

## Testing
Ran `go test ./internal/agent/` and `make lint test`; all pass.

## Open issues
None.
