---
role: engineer
status: done
attempt: 1
---
Adds a table test for the unexported `openText` helper in the UI detail page, so its branches are run by the tests. No production code changed.

## Changes
- internal/ui/detail_test.go: new `TestOpenText` covering nil block, waiting, needs-human, empty code, and a code with an escape sequence (checks `Clean` is applied).

## Testing
Ran `go test ./internal/ui -run TestOpenText`: pass. gofmt reports no issues. Did not run the full `make lint test`.

## Open issues
None.
