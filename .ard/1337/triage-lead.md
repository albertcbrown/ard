---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
When an agent finishes successfully but never writes its role file, the close-out should resume the agent once with a fixed instruction from the controller. If the file is still missing after that, the failure message should say so plainly. The change also tightens the last step of the starter reviewer prompts and stops `make lint` reporting the deliberately broken test fixture. The repository has only one triage planner, the engineer, so it plans all of this.

## Routing
- triage:engineer: plans the steps across close-out, the executor adapters (resume a session once, and skip adapters that cannot resume), the failure comment, the starter reviewer prompts under internal/roles, and the lint fixture fix. Also plans the fake-executor tests that the acceptance criteria list.
- worker engineer: Go code change with unit tests, plus a starter prompt text edit.

## Open issues
- The change touches several packages: close-out, the executor adapters and the starter roles. It also adds a new step to the job lifecycle. No architect role exists, so the engineer's plan should settle how a session is resumed for each adapter, and how the nudge counts against each job's turn and time limits.
- Only the starter prompts under internal/roles are in scope. The repository's own .ard/reviewers/ copy is human-owned and is out of scope for agents.
- Files likely overlap with other open issues: #1325 (close-out tests), #1293 and #1265 (starter drift), and #1319 (executor and worker run path).
- The lint fixture cleanup could be filed as its own issue. Here it stays in this plan as a small step.
