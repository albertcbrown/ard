---
role: engineer
status: done
attempt: 1
---
Adds a new test file in internal/gitx that calls Git.RmCached by name. It covers a tracked path, an untracked path, glob characters taken literally, several paths and a non-repository error. Size S, risk low.

## Open issues
- Issues 1163 and 1164 also add tests in this package. The plan uses its own new file to avoid conflicts.
