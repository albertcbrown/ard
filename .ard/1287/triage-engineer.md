---
role: engineer
status: done
attempt: 1
---
Adds unit tests for the two untested exported functions in internal/scanner: one for the open-synthetic-issue count, using a real temporary scanner store seeded with findings, and one for the first-line trimming helper. The tests go in a new test file, so the change is small and low risk.

## Open issues
- Another open issue also plans edits to the scanner package's pipeline files; the new test file avoids overlapping with them.
