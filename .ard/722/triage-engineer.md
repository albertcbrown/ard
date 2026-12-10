---
role: engineer
status: done
attempt: 1
---
Adds a body field to the open-issue snapshot, filled from the serve command's open-issues cache. It also adds start time and duration to timeline entries and reshapes the existing detail page with a labels-first list, a scrollable cleaned description and a selectable newest-first job list. The plan has eight steps with untrusted-text and golden tests. Size L, risk low to medium.

## Open issues
- The detail page already binds up/down and j/k to move between blocked issues. The plan gives up/down to job selection, so a maintainer should say where blocked-issue navigation should go (the plan leaves j/k for it).
- The snapshot has no job start time or duration today, so the plan adds both to `TimelineEntry`.
- `enter` on a job is inert until part 3 lands.
- Issue bodies can be large; the plan suggests capping the cached body at about 16 KB.
