---
role: lead
status: blocked
attempt: 1
---
This is part (b) of a three-part split of the triage-tick work. It moves candidate selection onto the in-memory mirror and adds a live re-read and admission step inside the claimed job. The issue depends on part (a), #1171, which is still open and has no plan yet, so it cannot start until #1171 lands.

## Routing
None. Once #1171 has merged, the issue should go to triage:engineer for the plan and to worker engineer for the change. The change stays inside internal/triage (candidates.go, deps.go, run.go) and its tests.

## Open issues
- Waiting on #1171, which adds the mirror data and tick guards that this change reads.
- The change moves the admission (timeline and permission) gate from the tick into the claimed job. The issue requires the owner to see any plan that touches admission before approving it.
