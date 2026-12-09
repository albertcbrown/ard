---
role: engineer
status: done
attempt: 1
---
Adds a doc comment above the exported Type const block (TypeAny, TypeIssue, TypePR) in the query package so the docs scanner no longer reports it.

## Changes
- internal/github/query/query.go: doc comment starting with TypeAny above the const block. Comment only, no code change.

## Testing
The previous run's `make lint test` exited 2 because `TestLockDiesWithProcess` in internal/controller failed. It is unrelated to this comment-only change. I reran it with `go test ./internal/controller -run TestLockDiesWithProcess -count=3` and it passed, so it looks flaky. All other packages passed. No tests were added, because the change is a comment.

## Open issues
- `go vet` prints a parse error for internal/roles/testdata/docs/skips/src/_x.go. It is an intentional fixture and not related to this change.
- `TestLockDiesWithProcess` is flaky under full-suite load.
