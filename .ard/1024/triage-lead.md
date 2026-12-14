---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported two unchecked Close error returns in the notify package's test file. The fix is a small test-only change in one file, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan the errcheck fixes for the two Close calls in the test helpers and confirm the change passes make lint test.
- worker engineer: test-only code change in one file.

## Open issues
None. Issues 1023 and 1025 are similar errcheck findings in other packages. They touch different files, so this issue can go ahead on its own.
