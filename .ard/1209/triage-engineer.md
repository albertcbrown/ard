---
role: engineer
status: done
attempt: 1
inputs:
  - path: go.sum
    provider: worker
---
Bumps github.com/charmbracelet/x/ansi from v0.12.0 to v0.12.1 in go.mod and go.sum, then runs the lint and test suite. Size S, risk low.

## Open issues
- Sibling dependency bumps touch the same go.mod and go.sum and may need a rebase.
