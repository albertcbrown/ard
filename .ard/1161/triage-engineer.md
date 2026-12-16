---
role: engineer
status: done
attempt: 1
---
Adds unit tests in the local executor package. They cover the Docker running-state check with a fake docker script, and the byte reader through the log tail path. Both helpers are used by production code, so nothing is removed. Size S, risk low.

## Open issues
- Issue #1160 covers the same package. The plan uses new test files to limit merge conflicts, but test function and helper names should be checked for clashes.
