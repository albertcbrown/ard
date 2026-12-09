---
role: engineer
status: done
attempt: 1
---
Adds a doc comment to the Status const block so the docs scanner's finding for StatusOpen is resolved.

## Changes
- internal/state/scannerdb/findings.go: comment above the const block, starting with StatusOpen. No code changes.

## Testing
Ran gofmt and go vet on the package; both clean. Did not run the full make lint test (comment-only change).

## Open issues
None.
