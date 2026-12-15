---
role: engineer
status: done
attempt: 1
---
Rewrites the polling loop in TestServeSecondInstanceExits so the pinned check sits in the loop condition, which clears the QF1006 finding. The plan has two steps in one test file. Size S, risk low.

## Open issues
- Issue #1138 (QF1008) also covers internal/servecmd and may edit the same test file, so the two changes could conflict at merge.
