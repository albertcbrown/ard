---
role: engineer
status: done
attempt: 1
---
Adds two new test files in internal/state that call Store.RecentJobs and ValidModel by name, with no production code changes. Size S, risk low.

## Open issues
- The tests go in new files rather than store_test.go and usage_test.go, so this change should not conflict with the pull request for #821, which edits those two files.
