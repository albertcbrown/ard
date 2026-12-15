---
role: engineer
status: done
attempt: 1
---
Adds one new test file in internal/gitx with tests that call DirtyPaths, CleanAll and AddForce by name, using the existing gittest helpers. Production code stays unchanged. Size S, risk low.

## Open issues
- Issues 1164 and 1165 also add tests in this package. This plan uses a new, separately named test file to avoid merge conflicts, but those workers should not pick the same filename.
