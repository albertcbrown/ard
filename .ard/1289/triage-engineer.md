---
role: engineer
status: done
attempt: 1
---
Adds a `TestWorkEntries` test to the workspace package's existing entries test file. It covers the missing directory, multi-owner listing, skipped non-directories and the error and unreadable-directory branches. Size S, risk low.

## Open issues
- Issue 1288 edits the same test file, so the two pull requests may need to land one after the other.
