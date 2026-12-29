---
role: engineer
status: done
attempt: 1
---
Resolves the merge of main into the branch for the dependency work (ignore docs/site, skip parked blockers, release links when a blocker is parked, new DeleteBlockedBy writer method).

## Changes
- Whole change as in the plan; this round only resolves the merge conflict.

## Conflicts
- internal/github/fake/fake_test.go: both sides added a test after the same spot (this branch's TestDeleteBlockedBy, main's TestPeekBlockedBy). Kept both as separate functions.

## Testing
Ran go vet ./... and go test ./internal/github/...; both pass. The full suite was not rerun after the merge.

## Open issues
None.
