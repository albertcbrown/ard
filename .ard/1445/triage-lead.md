---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A missing-tests scanner finding: the exported function that lists outstanding triage roles in the labels package is fully covered but no test calls it by name. The fix is a test-only change in that package, so only the engineer needs to plan it.

## Routing
- triage:engineer: name the test cases (pending counts as lead, done labels excluded, no duplicates, label order) and the test command.
- worker engineer: add a direct table-driven test next to the existing waiting tests; no production code change.

## Open issues
- Open issue 1431 (operator missing-tests) names the labels package in its plan. If it also adds a direct test for this function, one of the two may become redundant, so the engineer should check before writing it.
