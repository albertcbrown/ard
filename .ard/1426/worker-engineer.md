---
role: engineer
status: done
attempt: 1
---
Adds a table-driven unit test for the unexported quoteEach helper in the worker package, which the missing-tests scanner reported as never run. No production code changes.

## Changes
- internal/worker/pr_test.go (new): TestQuoteEach covering nil and empty input, a plain path, several paths, embedded backquotes, collapsed whitespace and blank strings.

## Testing
Ran `go test ./internal/worker/ -run TestQuoteEach -cover`; passes. gofmt reports nothing. I did not run the full `make lint test`.

## Open issues
None.
