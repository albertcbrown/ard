---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change deletes only the unused `facts` type, which is what the issue asks. No references remain and the package builds.

## Checks
- `grep facts internal/merger`: no remaining references.
- `go build ./internal/merger/` and `go vet ./internal/merger/`: clean.
- Lint entry point and coverage: not run; the change only removes a type, so there are no added lines to cover.
