---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found two unchecked close calls in the cleanup of one scanner test file. Checking or deliberately discarding those errors is a narrow, test-only change, so only the engineer needs to plan it.

## Routing
- triage:engineer: choose how to handle the close errors at both flagged lines and confirm that make lint test passes.
- worker engineer: test-only edit in internal/scanner.

## Open issues
None.
