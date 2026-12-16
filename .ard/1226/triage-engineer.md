---
role: engineer
status: done
attempt: 1
---
Adds a nullable migration for per-run created and held counts, records them in the scanner pipeline, and surfaces the last outcome and open count in the snapshot. The command center then shows an `open` column and `full`/`cap` markers on scanner rows, and Held, Filed and Backlog lines on the scanner page. The plan has 11 ordered steps with tests, goldens and docs. Size M to L, risk low.

## Open issues
- Overlaps files in the open plans for the internal/scanner and internal/ui lint cleanups, so small merge conflicts are possible.
- The golden update flag name should be confirmed in the ui tests before regenerating.
