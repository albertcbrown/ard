---
role: engineer
status: done
attempt: 1
---
Adds a doc comment above the exported Type const block (TypeAny, TypeIssue, TypePR) in the query package so the docs scanner no longer reports it. Comment only, no behaviour change.

## Changes
- internal/github/query/query.go: doc comment starting with TypeAny above the const block, already present on the branch from the earlier work.

## Testing
No code changed, so no new tests. I did not rerun the suite this round. Earlier rounds saw `TestLockDiesWithProcess` in internal/controller fail under full-suite load and pass when run alone.

## Open issues
- `TestLockDiesWithProcess` looks flaky and is unrelated to this change.
- `go vet` prints a parse error for the intentional fixture internal/roles/testdata/docs/skips/src/_x.go.
