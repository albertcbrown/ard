---
role: engineer
status: done
attempt: 1
---
Raises the pymdown-extensions lower bound to 14.0 in the docs requirements and verifies the strict docs build. mkdocs-material 9.8.2 has no upper cap on it, and CI's Python 3.12 meets the new minimum. Size S, risk low.

## Open issues
- Issues 1095 and 1096 edit the same requirements file, so a rebase may be needed.
