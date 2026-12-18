---
role: engineer
status: done
attempt: 1
---
Removes the unused `gitRunner` type alias from the local executor, which the `unused` linter reported as dead code.

## Changes
- internal/executor/local/git.go: deleted the `gitRunner` alias and its comment. The `workspace` import is still used by `ExecGit`.

## Testing
Ran gofmt, `go build ./...` and `go test ./internal/executor/local`; all pass. No new tests, since no behaviour changes. I did not run `make lint` or `make test`.

## Open issues
None.
