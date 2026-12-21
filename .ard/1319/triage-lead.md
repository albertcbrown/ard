---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a reliability fix in the controller. Worktree creation needs its own longer timeout, retries for transient kills, and a committer lane that keeps a finished agent's worktree so the push can be retried later. The engineer is the only triage role in this repository, so it plans the change and the engineer worker implements it.

## Routing
- triage:engineer: plan the change across the git helper, the executor and the committer lane. This covers the separate add timeout, the retry with backoff, the optional checkout limit and the duration logging, plus the fake-git tests, the committer-retry test and the docs/proposal.md note.
- worker engineer: Go code change with unit tests and a design-doc update.

## Open issues
- The change touches several packages (the git helper, the executor and the committer lane), and the repository has no architect role. The engineer's plan should settle where retry state for a kept worktree lives, so a retry never re-runs the agent.
- Issue 1318 also touches docs/proposal.md and close-out code. Watch for merge conflicts if both are worked on at once.
