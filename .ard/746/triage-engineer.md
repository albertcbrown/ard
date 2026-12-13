---
role: engineer
status: done
attempt: 1
---
Adds a pure refresh-label function and shows it at the right of header row 2 on view 6 (Issue list), following the owner's later placement decision. It has width fallbacks, an ASCII form and states for refreshing, never fetched and stale, with updated view-6 goldens and docs. Size M, risk low.

## Open issues
- Views 1 and 2 are left unchanged; a maintainer should say if view 1 should also show the label.
- View 6's title line already shows an "as of" time from the cache stamp. The plan keeps it, so the screen shows two freshness hints; a maintainer may want to drop it.
- The issue body places the label on view 2; the plan follows the owner's comment instead.
