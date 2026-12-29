---
role: engineer
status: done
attempt: 1
---
Refreshed the plan against current main and kept it: `git worktree add` gets its own 5-minute cap, a killed add is retried once, and the worker retries the push in place so a finished agent's result is kept. The symbols and line references in the plan still match the code. Size M to L, risk medium.

## Open issues
- Retry state for the push lives in memory, in the worker's push step, so a controller restart mid-retry falls back to the existing automatic retry. The worker must check what that retry does with the agent's work and record it in the PR.
- The checkout limit (step 3) may duplicate the existing per-repo lock; the plan lets the worker skip it if so.
- Issue 1318 also edits docs/proposal.md, so merge conflicts are possible.
