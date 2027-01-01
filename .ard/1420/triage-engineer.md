---
role: engineer
status: done
attempt: 1
size: L
risk: medium
---
Refreshes the implementation plan against main now that the blockers have closed. A triage role that ends blocked on an open Blocked-by link leaves the issue waiting and is re-run when the blockers close, and the stale closer now skips waiting issues. Size L, risk medium because it touches close-out, the triage claim filter, the release path and the approvals watch.

## Open issues
- Other open plans edit close-out code and docs/proposal.md, so expect merge overlap.
- Step 10 now adds the waiting label exclusion to both stale closer queries, as the product requirements ask.
