---
role: engineer
status: done
attempt: 1
---
Adds a new test file in internal/reaper that calls Finisher.Tidy directly. It covers the keep-worktree outcomes, a normal clean-up, clean-up errors, and an empty handle or nil Cleaner. Size S, risk low. There are no production code changes.

## Open issues
- Open issue #1251 plans edits to reaper.go and reaper_test.go. The plan uses a separate file, so the two shouldn't conflict.
