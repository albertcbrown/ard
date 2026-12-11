---
role: engineer
status: done
attempt: 1
---
Adds a read-only `issues` controller loop that lists open and recently closed issues and replaces the cache, a new `intervals.issues` config key, and an `R` key that wakes the loop through run-now with toasts. The plan has eight steps with tests that use only the GitHub fake. Size L, risk low.

## Open issues
- The 7-day closed window and `R` on view 1 are defaults chosen for the owner to confirm.
- The footer item depends on #743; if it has not landed, `R` goes in the help only.
- The cache cap of 200 also limits the open set, as it does today.
