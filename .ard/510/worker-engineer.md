---
role: engineer
status: done
attempt: 1
---
Adds the three missing doc comments the docs scanner reported in internal/github. Comment-only; no behaviour change.

## Changes
- internal/github/auth.go: doc comment on AppAuth.Kind.
- internal/github/types.go: doc comment on the AuthApp/AuthToken const block.
- internal/github/errors.go: doc comment on ConnectError.Error.

## Testing
Ran gofmt -l (clean), go build ./... and go test ./internal/github (pass). Did not run make lint.

## Open issues
None.
