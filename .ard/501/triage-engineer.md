---
role: engineer
status: done
attempt: 1
---
Adds Go doc comments to the three undocumented exported methods (PinIssue, RemoveLabel and Push) in internal/effects/live.go. The change is comments only, so it is size S and risk low. The worker should run `make lint test` to confirm.

## Open issues
None.
