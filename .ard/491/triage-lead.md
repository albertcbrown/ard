---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found an exported const block in internal/costblock with no doc comment. The fix is one comment line in costblock.go and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: write the doc comment step for the const block at internal/costblock/costblock.go and the test run.
- worker engineer: add the comment; no code or API change.

## Open issues
None.
