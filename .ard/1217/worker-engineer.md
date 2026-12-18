---
role: engineer
status: done
attempt: 1
---
Removes the unused `facts` struct from the merger package, which the unused linter flagged. No behaviour change.

## Changes
- internal/merger/candidates.go: deleted the `facts` type and its doc comment; imports are still used.

## Testing
Ran `go vet -tags integration ./internal/merger/` (clean) and `go test ./internal/merger/` (pass). No new tests: dead-code removal.

## Open issues
- `make lint` did not finish in this environment (module downloads exceeded the time limit), so the linter was not rerun. The build and vet confirm nothing references `facts`.
