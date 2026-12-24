---
role: engineer
status: done
attempt: 1
---
Adds one resume-and-write nudge for agents that finish successfully without writing their role file, a clearer failure message, a stricter last step in the starter reviewer prompts, and a lint fixture fix. The plan has eight steps with fake-executor tests. Size L, risk medium because it adds a lifecycle step across the claude adapter, three loops and the executors.

## Open issues
- The claude adapter currently disables session persistence; resuming needs it on for agent jobs, so the per-job session files must be checked against close-out allow paths and redaction.
- The Kubernetes executor may not support restarting an exited job; the plan skips the nudge there unless it can.
- The nudge does not run for jobs adopted by the reaper after a controller restart.
- `go vet ./...` normally ignores testdata and underscore files, so the lint fixture step starts with reproducing which tool actually parses it.
- Overlaps with open work on close-out tests, starter drift and the executor run path; merge order may matter.
