---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found that the unexported helper openText in the internal/ui detail page has no test coverage. The fix is test-only: a table test covering its three branches (waiting, blocked with a code, not blocked), so only the engineer needs to plan it.

## Routing
- triage:engineer: choose the test file, for example one of the existing detail tests in internal/ui, and list the branch cases and the test command.
- worker engineer: add the unit test. No production code change is expected.

## Open issues
- Issues #983 and #984 are also missing-tests findings in internal/ui. They may add to the same test files, so a maintainer may want to land them one after another to avoid merge conflicts.
