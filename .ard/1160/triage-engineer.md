---
role: engineer
status: done
attempt: 1
---
Adds one new test file in internal/executor/local with tests that call ExecGit and HostReach by name and run Local.dockerKill against a fake docker script. Size S, risk low, since only tests change.

## Open issues
- Issue 1161 also adds tests in this package. This plan uses its own test file to avoid merge conflicts, but the two pull requests should not reuse the same test function names.
