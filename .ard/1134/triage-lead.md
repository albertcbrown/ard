---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found two test-only selectors in the committer package that reach through an embedded field when they don't need to. The fix is a small mechanical edit to two test files with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the two selector simplifications and the lint and test run for the committer package.
- worker engineer: edit the two test files and re-run the linter and tests.

## Open issues
- Several sibling lint issues (for example #1146, which also covers the committer package) touch nearby code. They are independent, but a maintainer may want to batch them to avoid merge conflicts.
