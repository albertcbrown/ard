---
role: engineer
status: done
attempt: 1
---
Bumps the direct dependency charmbracelet/x/ansi from v0.12.3 to v0.12.4 in go.mod and go.sum, following the earlier bump's approach, then runs the build and the full lint and test target. Size S, risk low.

## Open issues
- The open bubbletea bump (#1366) also edits go.mod and go.sum, so whichever merges later may need a rebase.
