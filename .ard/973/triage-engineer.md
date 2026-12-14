---
role: engineer
status: done
attempt: 1
---
Adds change events to the mirror (emitted for both poll deltas and write-throughs), a dispatcher that wakes loops through the existing debounced wake, an approvals watch that reads only mirror data (no searches or per-issue blocker sweep), and a claim gate that pauses claiming loops when the last poll is older than three intervals. The plan has eight steps with tests and a proposal update. Size M to L, risk medium because it changes when every claiming loop may run.

## Open issues
- The stale pause as specified covers every loop that reports `Claims() == true`, so merges, scanner filings and stale closes pause too. Please confirm that is intended.
- Where the dispatcher lives depends on what the architecture test allows `internal/controller` to import; the plan names the fallback (`internal/servecmd`).
- The issue's rough size is M; this plan estimates the work at the top of M or the bottom of L.
