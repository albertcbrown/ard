---
role: engineer
status: done
attempt: 1
---
Refreshed against main: the existing plan still holds. It adds change events to the mirror, a wake dispatcher on the debounced wake path, an approvals watch that reads only mirror data, and a claim gate that pauses claiming loops when the last poll is older than three intervals. Size M to L, risk medium because it changes when every claiming loop may run.

## Open issues
- The stale pause covers every loop that claims, so merges, scanner filings and stale closes pause too. Please confirm that is intended.
- If the architecture test forbids `internal/controller` importing `internal/mirror`, the plan puts the dispatcher in `internal/servecmd`.
- The estimate is the top of M or the bottom of L, above the issue's rough size.
