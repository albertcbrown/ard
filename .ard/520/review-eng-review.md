---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds three doc comments in internal/github/http.go, each starting with the method name. They match the code (404 swallowed in RemoveLabel; empty SHA, 405, 409 and not-merged handling in MergePR), and no behaviour changes. Approved.

## Checks
- Lint: `make lint` ran `go vet ./...` and then `gofmt -l .`. gofmt reported a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a test fixture the change did not touch. `gofmt -l internal/github` is clean and `go build ./internal/github` succeeds.
- Diff coverage: skipped; the change adds comments only.
