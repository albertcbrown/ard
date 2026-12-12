---
role: engineer
status: done
attempt: 1
---
Reorders view 2 so Waiting on you comes first, and splits the Intake column into stacked Scanners and Triage sections. Each section has its own title, count and countdown, adaptive heights, one shared j/k list, and `n` run-now on intake cards. The plan has ten steps, with table tests and regenerated goldens. Size L, risk medium.

## Open issues
- Pending, unclaimed issues are not cards today. The plan builds them from issue labels, and the worker must read the claim label names in internal/labels/ard.go, because the snapshot has no explicit claimed flag.
- The footer and help wording overlaps #743, which is not merged. Whichever lands second must rebase.
- A maintainer should confirm the card worker naming in Scanners: scanner name alone, or `scanner:name` as the proposal doc shows.
