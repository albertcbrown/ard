---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a post-job check to the host executor that catches writes outside the job worktree, fails the job with a clear reason and handles the stray files. It also covers the prompt preamble, the HOME setting for host jobs, and a note in the proposal doc. Only the engineer triage role exists, so the engineer plans it and the engineer worker implements it.

## Routing
- triage:engineer: find out what the host executor already does about HOME and the preamble, then plan the detection, cleanup, failure reason, log event, tests with a fake agent, and the docs update.
- worker engineer: executor code change with tests and the docs/proposal.md update.

## Open issues
- No product-manager, architect, designer or documentation-planner roles exist, so the engineer's plan should also cover the user-visible failure message and the doc change.
- Several open issues (for example the one about the command-center spend cap) also edit docs/proposal.md, so merge conflicts there are possible.
- The detection may need to tell apart directories made by jobs running at the same time under the shared work directory. The plan should make sure one job's check never flags or removes another job's files.
