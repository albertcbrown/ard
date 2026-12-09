---
role: engineer
status: done
attempt: 1
---
Adds a doc comment above the exported Type const block (TypeAny, TypeIssue, TypePR) in the query package, so the docs scanner no longer reports it. Comment only, no behaviour change.

## Changes
- internal/github/query/query.go: doc comment above the const block.

## Testing
The previous `make lint test` run failed in internal/controller TestLockDiesWithProcess, a process-lock test unrelated to this comment. Rerunning it alone passes, so it looks flaky. All other packages passed. The comment-only change needed no code fix.

## Open issues
- The earlier lint output also printed a parse error for internal/roles/testdata/docs/skips/src/_x.go. It is an intentional fixture, not part of this change.
