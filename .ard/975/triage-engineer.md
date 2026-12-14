---
role: engineer
status: done
attempt: 1
---
Adds open-PR polling with an ETag to the mirror (head, draft, reviews, check summaries, 60 s re-read while pending), a checks-went-green event that wakes the merger, and moves prwatch onto the mirror so it no longer lists all PRs. The plan has nine steps with tests. Size M to L, risk medium.

## Open issues
- The merger keeps its own live open-PR listing and all merge-time reads, as the issue asks; only prwatch loses its listing.
- Closed PRs older than the mirror's 7-day window are no longer seen by prwatch, which acts only on PRs it saw open.
- The `internal/architecture` test should be checked before the worker imports `internal/prgate` into `internal/servecmd`.
