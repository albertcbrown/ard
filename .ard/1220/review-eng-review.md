---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change deletes two unused symbols (`ilSortNames`, `logViewport.resetX`) that the issue lists. No Go code references either, and the package builds. Approved.

## Checks
- `go build ./internal/ui/` and `go vet ./internal/ui/` pass.
- Search shows no remaining Go references to either symbol.
- The full lint entry point and coverage were not run; the change only removes dead code, so there are no added lines to cover.
