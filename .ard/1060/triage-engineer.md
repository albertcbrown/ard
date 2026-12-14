---
role: engineer
status: done
attempt: 1
---
Discards the unchecked Close and Release errors explicitly with `_ =` in internal/servecmd, matching the style already used in other packages, and keeps the `logs:` stderr line identical. Size S, risk low.

## Open issues
- Issue #1059 is also an errcheck issue for internal/servecmd, covering other files. Check it for overlap, since both may touch the same package at once.
