---
role: engineer
status: done
attempt: 1
---
Refreshed the plan against main. It adds a nullable migration for per-run created and held counts and records them in the scanner pipeline. It also adds the last outcome and open count to the snapshot, an `open` column with `full`/`cap` markers on scanner rows, and Held, Filed and Backlog lines on the scanner page. The plan has 11 ordered steps with tests, goldens and docs. Size is M to L and risk is low.

## Open issues
- All the symbols and files the plan names still exist on main. The migration number 0004 is still free.
- The golden update flag is `-update` (`internal/ui/ui_test.go`), and the plan now says so.
- No protected paths are touched.
