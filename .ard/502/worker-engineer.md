---
role: engineer
status: done
attempt: 1
---
Adds doc comments to three exported methods on Live in internal/effects, so the docs scanner no longer reports them as undocumented.

## Changes
- internal/effects/live.go: doc comments, each starting with the method name, on UpdateIssue, UpdateIssueBody and UpdateBranch. Comments only; no code change.

## Testing
gofmt -l internal/effects prints nothing and go build ./internal/effects succeeds. I did not run `make lint test` or the docs scanner, since the change is comments only.

## Open issues
None.
