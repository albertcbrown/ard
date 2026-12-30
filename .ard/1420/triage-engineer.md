---
role: engineer
status: done
attempt: 1
size: L
risk: medium
---
Adds the implementation steps: a triage role that ends blocked on an open Blocked-by link leaves the issue waiting, records one event, and is re-run when the blockers close, with release, claim, stage board and docs changes. Size L, risk medium because it touches close-out, the claim filter and the release path.

## Open issues
- Other open plans edit close-out code and docs/proposal.md, so expect merge overlap.
- The stale closer may close a scanner issue that waits past the inactivity limit; a maintainer should decide whether it should skip waiting issues.
