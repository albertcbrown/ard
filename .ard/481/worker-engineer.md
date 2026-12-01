---
role: engineer
status: done
attempt: 1
---
Adds the three missing doc comments reported by the docs scanner in internal/closeout. Comments only; no behaviour change.

## Changes
- internal/closeout/next.go: doc comment on NextReq.String.
- internal/closeout/plan.go: block comment above the Outcome const block.
- internal/closeout/closeout.go: block comment above the Phase const block.

## Testing
gofmt clean, go vet and go test for internal/closeout pass. Full `make lint test` was not run to completion (the combined run timed out in my environment). No new tests; comments cannot change behaviour.

## Open issues
None.
