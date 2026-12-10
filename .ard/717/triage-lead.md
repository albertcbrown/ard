---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
When the triage gate starts a worker, it should wake the workers loop right away, the same way close-outs, approvals and unblocks already wake the next loop. This is an internal controller change: an injected wake callback in the triage gate, a new wake reason constant, and the wiring in servecmd. It needs only the engineer's plan.

## Routing
- triage:engineer: implementation steps for the wake hook on the gate's start path (one wake per tick, nil-safe, nothing under dry-run), the servecmd wiring, and the triage tests.
- worker engineer: Go change in internal/triage, internal/controller and internal/servecmd, plus unit tests, verified with make lint test.

## Open issues
- The only user-visible change is a new reason value in the controller.wake log line. If operator docs list the wake reasons, the engineer should update that list. No separate documentation role is needed.
