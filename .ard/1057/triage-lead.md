---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported unchecked error returns in test files of the internal/roles package. Every finding is in a _test.go file and none changes behaviour, so the engineer can plan and make the fix without product or design input.

## Routing
- triage:engineer: list the call sites per file and choose how each test handles the error (fail the test, or discard it on purpose in cleanup); the test run is make lint test.
- worker engineer: test-only code change in internal/roles.

## Open issues
- Issue 1074 (nolint findings in internal/roles) touches the same package and may edit some of the same test files. Landing the two one after the other avoids merge conflicts.
