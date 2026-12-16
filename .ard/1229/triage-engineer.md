---
role: engineer
status: done
attempt: 1
---
Plans a fix so a job is marked cleaned only after its directories are really removed, so step worktrees and homes go with their job, and adds an orphan sweep in the reaper that honours dry-run and skips running and kept jobs. Size L, risk medium because the sweep deletes directories in a shared work directory.

## Open issues
- The cause of the false cleaned mark is inferred from the code (a missing or undecodable handle is still marked cleaned); the worker should confirm it with a failing test first.
- Checking the owner's host after deploy cannot be done in CI; a maintainer must confirm it.
- Plans #1218 and #1216 touch internal/reaper/harness_test.go and internal/executor/workspace/remove_test.go; expect merge conflicts.
- The sweep honours ard:keep only through keep_until, since it makes no GitHub calls.
