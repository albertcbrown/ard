---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the three exported HTTP methods the docs scanner flagged, so they are documented.

## Changes
- internal/github/http.go: doc comments on `AppID`, `AddLabels` and `CreateComment`. Comments only, no behaviour change.

## Testing
Ran `go build ./...`, `gofmt -l` (clean) and `go test ./internal/github`; all pass. I did not run `make lint` or the docs scanner.

## Open issues
None.
