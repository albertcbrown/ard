---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a narrow robustness fix in the committer's lane worktree setup. Before it adds a lane worktree, the committer should clear a stale half-added entry, one whose directory is missing and whose lock reason is "initializing", and then retry the add once. Every other locked entry stays untouched. The change stays inside the committer and possibly its git helpers, and it has clear acceptance tests, so only the engineer needs to plan it.

## Routing
- triage:engineer: find the lane worktree add path in the committer and the git helper package, define the narrow recovery condition and the new log event, and plan the two acceptance tests.
- worker engineer: Go code change with unit tests in the committer and, if needed, the git helper package.

## Open issues
- The recovery must only unlock and prune an entry that is both missing and locked with the exact "initializing" reason. The plan should show how the worker reads the lock reason from the bare clone's worktree metadata without touching other lanes' entries.
- If the new committer.lane_recovered event belongs in a documented list of log events, the engineer should include that doc update in the plan.
