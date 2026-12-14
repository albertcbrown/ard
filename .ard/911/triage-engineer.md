---
role: engineer
status: done
attempt: 1
---
Adds an `m` key that inserts a marker line at the end of a live log, on the Log tab and the job page. Marks are kept by entry sequence outside the log entries, pruned when trimmed, dropped on job switch, and refused with a toast on finished logs. The plan has nine steps with tests and goldens. Size M, risk low.

## Open issues
- The scanner page run log has no stable entry sequence, so the plan gives it only the toast. A maintainer should confirm that is acceptable.
- Open issue 954 also touches internal/ui/jobpage.go and internal/ui/scannerpage.go, so the two may conflict when merged.
