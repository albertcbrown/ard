---
role: engineer
status: done
attempt: 1
---
Adds a new test file internal/ui/keys_test.go covering PRURL, Model.View and OpenBrowser. OpenBrowser is tested with a stub opener script on a temporary PATH, so no real browser starts. Size S, risk low.

## Open issues
- Issue #844 covers the same package. The tests go in a new file to avoid conflicts with it, but a maintainer may still want to merge the two in order.
- Issue #776 edits internal/ui/keys.go. This plan only adds tests, so overlap is unlikely.
