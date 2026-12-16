---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports that the exported method Git.RmCached in internal/gitx has no test that calls it by name. Adding a unit test is a narrow change inside one package with no behaviour change, so it only needs the engineer's plan and the engineer worker.

## Routing
- triage:engineer: pick the test file and cases, for example staging the removal of a tracked path and ignoring an untracked one, and confirm the test run.
- worker engineer: add the test in internal/gitx.

## Open issues
- Issues 1163 and 1164 are other missing-tests findings in the same package. Their tests may land in the same test file, so the PRs could conflict and need a rebase.
