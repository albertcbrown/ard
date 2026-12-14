---
role: engineer
status: done
attempt: 1
---
Refreshed against main: adds a post-exit check to host jobs that finds, logs and removes new non-job entries in the shared work directory and fails the job with a clear reason. It also adds a preamble line telling agents to stay in the current directory and a test that pins HOME to the job home, and it records the check in the proposal. Size M, risk medium because it runs on every host job's exit and deletes files.

## Open issues
- HOME is already the job home for host jobs (`hostEnv` in `internal/executor/local/env.go`), so the earlier incident probably used an absolute path. The post-exit check is the real protection.
- The check of the controller's clone is not planned, since the bare clone has no worktree to compare; say if it is wanted.
- Naming the path from the agent's final message (item 3 of the issue) is left as a follow-up.
- Stray files are deleted, not kept; the paths stay in the log and the failure reason.
- A stray from a concurrent job may be attributed to whichever job exits first.
- docs/proposal.md is also edited by several other open issues, so expect merge conflicts.
