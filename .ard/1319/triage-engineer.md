---
role: engineer
status: done
attempt: 1
---
Gives `git worktree add` its own 5-minute cap, retries a killed add once, and makes the worker retry the push in place so a finished agent's result is kept. The plan has seven steps with fake-git tests and a design-doc update. Size M to L, risk medium.

## Open issues
- The issue asks that a lane setup failure never re-run the agent. The plan keeps the retry state in memory, in the worker's push step, rather than persisting it, so a controller restart mid-retry falls back to the existing automatic retry. The worker must check what that retry does with the agent's work.
- The checkout limit (step 3) may duplicate the existing per-repo lock; the plan lets the worker skip it if so.
- Issue 1318 also edits docs/proposal.md, so merge conflicts are possible.
