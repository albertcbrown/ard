---
role: engineer
status: done
attempt: 1
---
Re-plans the pflag bump to v1.1.0 in go.mod and go.sum, treating the new bool-flag help format as accepted so the worker no longer stops on it. It also says to update any quoted old help output, and triage found none. Size S, risk low.

## Open issues
- Sibling dependency bumps also edit go.mod and go.sum, so a rebase may be needed.
