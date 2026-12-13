---
role: engineer
status: done
attempt: 1
---
Adds three table-driven tests to the existing timefmt test file, for the display-zone clock-with-seconds formatter, the set check and the current-zone log attribute replacer. No production code changes. Size S, risk low.

## Open issues
- The tests touch the process-wide zone, so they must save and restore it; the plan says how.
- Issues #841 and #842 will likely edit the same test file, so run them one after another to avoid merge conflicts.
