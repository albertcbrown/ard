---
role: engineer
status: done
attempt: 1
---
Fixes the seven errcheck findings in internal/effects. Production code gets explicit discards that keep behaviour as it is, and tests now fail on setup, write and close errors. Size S, risk low.

## Open issues
- Chosen for ledger.go: close errors are discarded explicitly rather than returned, so callers see no change. A maintainer who wants close errors returned from the read path should say so.
