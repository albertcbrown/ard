---
role: engineer
status: done
attempt: 1
---
Card worker labels in the Issues view drop the stage prefix when it matches the column and keep it (`stage:role`) otherwise, so cards read `worker` in Work but `scanner:cve` in Intake. The merge of main into the branch is resolved.

## Changes
- internal/ui (stages and cards) and its goldens: the prefix rule and tests (`TestCardRole`, `TestBuildStagesRolePrefix`).
- docs/proposal.md: view 2 paragraph describes the prefix rule.

## Testing
After resolving the merge, `go build ./...` and `go test ./internal/ui` pass.

## Conflicts
- docs/proposal.md: both sides edited the view 1 and view 2 paragraphs. Kept main's view 1 paragraph (the Budget & limits description) and this branch's view 2 paragraph (the prefix rule). No markers remain.

## Open issues
None.
