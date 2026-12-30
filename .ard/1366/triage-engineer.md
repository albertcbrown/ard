---
role: engineer
status: done
attempt: 1
---
Upgrades charm.land/bubbletea/v2 from v2.4.1 to v2.4.2 in go.mod and go.sum, then runs `make lint test`. Size S, risk low, since only the `ard serve` TUI in internal/ui uses it.

## Open issues
- #1367 (the ansi bump) also edits go.mod and go.sum, so whichever PR lands second may need a rebase.
