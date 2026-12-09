---
role: engineer
status: done
attempt: 1
---
Adds doc comments to the undocumented exported methods the docs scanner reported in internal/scanner. Comment-only change.

## Changes
- internal/scanner/loop.go: doc comments on Loop.Name, Loop.Claims and Loop.Interval (gofmt realigned the bodies).
- internal/scanner/store.go: doc comment on ScanError.Error describing the precedence of its cases.

## Testing
Ran gofmt -l (clean after formatting), go vet and go test on ./internal/scanner/; all pass. No new tests, as nothing behavioural changed.

## Open issues
None.
