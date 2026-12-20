---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner flagged an unused struct field in a test helper in the reaper package. This is a narrow, test-only cleanup with no behaviour or interface change, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the field has no readers, plan removing it (and any assignments) and the lint and test run.
- worker engineer: test-only code cleanup in the reaper package.

## Open issues
- Issue #1275 (errcheck findings in the same package) may touch the same test files; the two changes are independent but could conflict if worked on at once.
