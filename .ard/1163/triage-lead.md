---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A missing-tests scan found three exported methods in internal/gitx that no test calls: Git.AddForce, Git.CleanAll and Git.DirtyPaths. The fix is test-only and stays inside one package, so only the engineer needs to plan it.

## Routing
- triage:engineer: pick the test files and fixtures, for example the existing gittest helpers, and plan tests that call each method by name.
- worker engineer: add the unit tests and leave production code alone.

## Open issues
- Issues 1164 and 1165 cover other methods in the same package (EntryAt, FullVersion, ResetHard, RmCached), so they are not duplicates. Their tests may land in the same _test.go files, which could cause merge conflicts if they run at the same time.
