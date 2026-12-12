---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner flagged the Level constant block in internal/hoststat as having no doc comment. The fix is a single comment above the block in one file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the comment wording and that make lint test still passes.
- worker engineer: add the block doc comment in internal/hoststat/types.go.

## Open issues
- Open issue #768 plans to change internal/hoststat/types.go as well. The two edits are small and should not conflict, but whichever merges second may need a rebase.
