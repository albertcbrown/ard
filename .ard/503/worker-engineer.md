---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the exported methods Live.UpdateLabel and Live.UpdatePR, which the docs scanner reported as undocumented. Comment-only; behaviour is unchanged.

## Changes
- internal/effects/live.go: a doc comment above UpdateLabel and one above UpdatePR, each starting with the method name. The UpdatePR comment also notes that it rejects a non-positive pull request number.

## Testing
Ran gofmt (clean), `go build ./internal/effects/` and `go test ./internal/effects/`; all pass. I did not run `make lint`. No new tests, as only comments changed.

## Open issues
None.
