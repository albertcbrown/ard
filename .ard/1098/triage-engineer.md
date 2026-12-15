---
role: engineer
status: done
attempt: 1
---
Bumps the lipgloss module from v2.1.0 to v2.1.1 in go.mod and go.sum with the go tool, then builds and runs the full test suite. Size S, risk low.

## Open issues
- The bubbletea upgrade in issue 1097 also edits go.mod and go.sum, so the two pull requests should be merged one after the other. The second will need a rebase.
