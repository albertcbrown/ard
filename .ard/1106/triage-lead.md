---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found one staticcheck QF1001 hint in a single test file in the servecmd package: a negated compound condition that could be rewritten using De Morgan's law. This is a small, local change to the test's code with no change in behaviour, so it only needs the engineer.

## Routing
- triage:engineer: confirm the rewritten condition is logically equivalent, and that `make lint test` passes with the finding cleared.
- worker engineer: rewrite the one condition in the servecmd reaping test.

## Open issues
None.
