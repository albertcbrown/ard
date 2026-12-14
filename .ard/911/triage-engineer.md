---
role: engineer
status: done
attempt: 1
---
Refreshed against main: the existing plan still holds. It adds an `m` key that marks the end of a live log on the Log tab and job page, stored by entry sequence outside the log entries, with a toast on finished logs and on the scanner page. Size M, risk low.

## Open issues
- The scanner page run log has no stable entry sequence, so it gets only the toast; a maintainer should confirm that is acceptable.
- Issues 973 and 957 also name docs/proposal.md, and 973 names internal/ui, so merges may conflict; 954 has closed.
