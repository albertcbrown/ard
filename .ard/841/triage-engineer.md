---
role: engineer
status: done
attempt: 1
---
Adds table-driven tests in internal/timefmt/timefmt_test.go that call Zone.DateTimeSec, Zone.Day and Zone.DayAbbr by name, including DayAbbr's fallback for an unparseable day. No production code changes. Size S, risk low.

## Open issues
- Two other open missing-tests issues for the same package edit the same test file, so their pull requests may conflict. Using distinct test names and merging them one after another avoids this.
