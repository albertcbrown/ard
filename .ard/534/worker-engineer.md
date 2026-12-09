---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the three exported Fake methods the docs scanner flagged (ListTimeline, MarkReady, MergePR). The branch already holds this complete change from an earlier run; no further edits were needed.

## Changes
- internal/github/fake/fake.go: doc comments above Fake.ListTimeline, Fake.MarkReady and Fake.MergePR, each starting with the method name.

## Testing
Ran `go build ./...` and `go vet ./internal/github/fake`; both pass. Comment-only change, so no tests were added. I did not run `make lint test` or the docs scanner.

## Open issues
None.
