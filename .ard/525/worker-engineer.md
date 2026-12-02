---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the three exported TokenAuth methods (Kind, Transport, Token) that the docs scanner reported as undocumented. Comment-only; behaviour is unchanged.

## Changes
- internal/github/auth.go: doc comments above TokenAuth.Kind, TokenAuth.Transport and TokenAuth.Token, each starting with the method name and containing no token value.

## Testing
gofmt reports nothing on internal/github; go test ./internal/github passes. No new tests, since only comments changed. I did not run the full make fmt lint test.

## Open issues
None.
