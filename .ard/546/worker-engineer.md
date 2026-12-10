---
role: engineer
status: done
attempt: 1
---
Adds a doc comment to `ScanError.Error` in the scanner package, describing its precedence (timeout, decode errors, wrapped error, exit status). Main already documents `Loop.Name`, `Claims` and `Interval` with its own comments, so those come from main.

## Changes
- `internal/scanner/store.go`: doc comment on `ScanError.Error`.
- `internal/scanner/loop.go`: merge only; main's comments on `Name`, `Claims` and `Interval` are kept.

## Testing
Ran `gofmt -l internal/scanner` (clean), `go vet ./internal/scanner/` (clean) and `go test ./internal/scanner/` (pass). The change is comment-only, so no tests were added.

## Conflicts
- `internal/scanner/loop.go`: both sides added doc comments to the same three methods. I kept main's wording, which is more specific about `Claims`, and removed the branch's duplicate. No markers remain.

## Open issues
None.
