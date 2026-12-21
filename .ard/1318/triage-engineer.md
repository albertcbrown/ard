---
role: engineer
status: done
attempt: 1
---
Moves the Blocked by hook in the triage close-out ahead of the `:done` label and the wake, and adds a second guard so the gate and worker claim wait while a triage job is still closing. The gate also reads blockers live when deciding to start. Size M, risk medium because every triage close-out passes through the reordered code.

## Open issues
- The plan does both remedies from the issue. The reorder alone fixes the race, and the close-out guard is defence in depth.
- Issues #1279 and #1269 change nearby gate and mirror code, so the worker may need to rebase.
