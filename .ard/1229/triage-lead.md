---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a bug fix to executor retention. Jobs are being recorded as cleaned while their worktrees and homes still exist, and the homes left by worker test and fix steps are never removed. The work stays within the reaper and executor workspace/local packages and the Retention section of docs/proposal.md, so the engineer can plan it and implement it.

## Routing
- triage:engineer: find the cause of the false cleaned_at, then plan the step-artefact removal and the orphan sweep (honouring dry-run and leaving running and ard:keep jobs alone) and the table-driven tests.
- worker engineer: code change in internal/reaper and internal/executor/workspace (and local), with tests and the Retention update in docs/proposal.md.

## Open issues
- The last done-when item is checked on the owner's host: no stale entries in the work directory after the first sweep. CI cannot test this, so a maintainer must confirm it after deploying.
- The orphan sweep deletes directories in the shared work directory. Reviewers should check that it never touches entries of running jobs, jobs under ard:keep, or the directory of the job that is running the sweep.
- Plan #1218 also touches internal/reaper (harness_test.go). Expect possible merge conflicts.
