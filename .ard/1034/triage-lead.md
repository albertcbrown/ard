---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported three unchecked Close calls in test cleanup functions in the prwatch package. This is a narrow change to test code only, so it needs only the engineer's plan and the engineer worker.

## Routing
- triage:engineer: confirm the three call sites and choose how to handle the Close errors in the test cleanups, then plan a make lint test run.
- worker engineer: edit the two prwatch test files so errcheck passes.

## Open issues
- Issues 1033 and 1035 report the same errcheck pattern in other packages. They are separate issues and do not overlap with this one.
