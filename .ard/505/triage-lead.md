---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found that one exported const block in internal/executor has no doc comment. It is the block of job lifecycle State values. The fix is one doc comment above that block, with no change in behaviour, so only the engineer is needed to plan it.

## Routing
- triage:engineer: name the exact comment placement (directly above the State const block in internal/executor/executor.go) and the lint/test run.
- worker engineer: add the doc comment; no code or behaviour change.

## Open issues
None.
