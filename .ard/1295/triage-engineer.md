---
role: engineer
status: done
attempt: 1
---
Bumps the bubbletea dependency from v2.3.0 to v2.4.1 with the go tool, then runs the build, lint and tests, and fixes internal/ui only if the new release needs it. Size S, risk low.

## Open issues
- The earlier upgrade (#1097) was merged normally and not reverted or pinned, so the "regression" label only means the scanner found a newer release.
- Issue #1296 also edits go.mod and go.sum, so the two will conflict on go.sum. Land them one after the other.
