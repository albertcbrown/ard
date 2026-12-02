---
role: engineer
status: done
attempt: 1
---
Adds the three missing doc comments on exported HTTP methods in internal/github, clearing the docs scanner findings. Comments only; no behaviour change.

## Changes
- internal/github/http.go: doc comments for HTTP.ListTimeline, HTTP.ListRulesets and HTTP.MarkReady.

## Testing
Ran gofmt, go build and go vet on ./internal/github: clean. Did not run `make lint test` or the docs scanner; comment-only change.

## Open issues
None.
