---
role: engineer
status: done
attempt: 1
---
Adds a Linux-only test file in internal/jobexec that starts child processes and checks that peekChild returns an exited child's pid without reaping it, and returns 0 when none has exited. No production code changes. Size S, risk low.

## Open issues
- Coverage only counts when the scan runs on Linux; the build tag keeps other platforms building.
- The test must not run in parallel, because waitid sees every child of the test process.
