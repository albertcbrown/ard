---
role: engineer
status: done
attempt: 1
---
Re-checked the existing plan against current main: the three methods are still untested, so the plan stands. It adds table-driven tests for Zone.DateTimeSec, Zone.Day and Zone.DayAbbr (including the unparseable-day fallback) in internal/timefmt/timefmt_test.go, with no production changes. Size S, risk low.

## Open issues
- Issue #842 also edits internal/timefmt/timefmt_test.go, so its pull request may conflict. Distinct test names and merging one after the other avoids this.
