---
role: engineer
status: done
attempt: 1
---
Re-checked the existing plan against current main: it bumps the bubbletea dependency to v2.3.0 with the go tool, which updates go.mod and go.sum, then runs build, lint and the internal/ui tests, with small API fixes only if needed. Size S (up to M), risk low to medium because it drives the whole TUI.

## Open issues
- The lipgloss bump in #1098 also edits go.mod and go.sum, so the two should merge one after the other.
