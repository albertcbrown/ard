---
role: engineer
status: done
attempt: 1
---
Re-checked the existing plan against current main and kept it: a job is marked cleaned only after its directories are removed, step worktrees and homes go with their job, and a reaper sweep removes orphans while honouring dry-run and skipping running and kept jobs. Size L, risk medium because the sweep deletes directories in a shared work directory.

## Open issues
- The cause of the false cleaned mark is inferred from the code (a missing or undecodable handle is still marked cleaned); the worker should confirm it with a failing test first.
- Checking the owner's host after deploy cannot be done in CI; a maintainer must confirm it.
- The sweep honours ard:keep only through keep_until, since it makes no GitHub calls.
- The two plans that blocked this one have closed; the conflicts expected in internal/reaper/harness_test.go and internal/executor/workspace/remove_test.go should now be small.
