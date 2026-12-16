---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found two unused declarations in the internal/ui package: a sort-name array in the issue list and a viewport helper method in the log view. This is a narrow cleanup inside one package, so it needs only the engineer's plan and the engineer worker.

## Routing
- triage:engineer: confirm each symbol has no references, decide whether to delete it or wire it in, and name the lint and test run.
- worker engineer: remove or use the two unused declarations and run make lint test.

## Open issues
- Issue 1209 (an ansi dependency bump) also names internal/ui. The two changes should not touch the same lines, but whichever merges second may need a rebase.
