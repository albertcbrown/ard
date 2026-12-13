---
role: engineer
status: done
attempt: 1
---
Plans a change so the Done column lists only issues closed as completed in the last 24 hours, newest first. The cache gains close time and reason, the jobs table supplies first-job time, per-stage counts and the PR, and the card and detail show the PR, total cost, time taken and job breakdown. Size L, risk medium because it changes the snapshot struct and many goldens.

## Open issues
- The cache stores neither close time nor close reason today. The plan adds them from the existing issues loop, with no extra GitHub call.
- The merged PR is taken from the newest job record with a PR, so no GitHub call is needed. An issue closed by a PR that ard did not run a job on shows `-`.
- Queue time from `ard:pending` is not recorded, so "took" starts at the first job.
- Step 5 refers to the shared duration formatter by role: the worker should pick the one #738 designated in internal/ui.
