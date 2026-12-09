---
role: engineer
status: done
attempt: 1
---
Adds the missing doc comment on `Finding.String` in internal/imagescan, as the plan describes. Comment only; no behaviour change.

## Changes
- internal/imagescan/imagescan.go: doc comment starting with the method name, describing both output forms.

## Testing
gofmt clean and `go build ./internal/imagescan` passes. Did not run `make lint test` or the docs scanner; no code changed.

## Open issues
None.
