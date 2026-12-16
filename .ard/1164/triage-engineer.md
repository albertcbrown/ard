---
role: engineer
status: done
attempt: 1
---
Adds three table-driven tests in internal/gitx: one for EntryAt, one for ResetHard and one for FullVersion. There are no production code changes. Size S to M, risk low.

## Open issues
- Two other open issues for internal/gitx may edit the same test files, so landing the three one after another would avoid merge conflicts.
