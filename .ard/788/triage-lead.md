---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner found one errcheck problem: a deferred file close in a test helper in the claude agent package doesn't check its error. It's a small, test-only fix in one file, so only the engineer needs to plan it, and the engineer worker will make the change.

## Routing
- triage:engineer: pick how to handle the close error in the test helper, following the existing errcheck pattern in the repo, and confirm that make lint test passes.
- worker engineer: a one-line test-only change in internal/agent/claude/display_test.go.

## Open issues
None.
