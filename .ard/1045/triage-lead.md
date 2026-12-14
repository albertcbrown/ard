---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported three unchecked Close errors in the reviewer package: one in production code and two in test cleanup. Each is a small fix inside one package with no change to behaviour or interfaces, so only the engineer needs to plan it.

## Routing
- triage:engineer: choose how to handle each Close error (for example, fold the deferred close error into the returned error in aid.go, and check or log it in the test cleanups), and confirm the lint and test run.
- worker engineer: small code change in the reviewer package.

## Open issues
None. Sibling lint issues for other packages are open separately and do not overlap with this package.
