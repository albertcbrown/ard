---
role: engineer
status: done
attempt: 1
---
Plans the move of triage candidate selection onto the mirror only, with a live re-read and the unchanged admission gate run inside the claimed job, and unknown blockers holding the issue for the tick. The plan has six steps and the three named tests. Size M, risk medium because it moves the admission gate.

## Open issues
- The issue requires the owner to see this plan before approval, because it moves the admission (timeline and permission) gate from the tick into the job.
- The only live blocker reads were in the fan-in gate, which stays on the tick until #1173. With the fallback removed, an issue with unknown blockers waits until the mirror poller fills them.
- Dry-run lists would-claim candidates without running the gate, since the gate now runs in the job.
- The plan overlaps #1279 and #1269 (blocker handling and `fanin.go`); whichever lands second should rebase.
