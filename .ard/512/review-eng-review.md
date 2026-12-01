---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds three doc comments to HTTP.CreateIssue, HTTP.CreateLabel and HTTP.CreatePR, the three methods the issue lists. Each comment starts with the method name, and the claims I checked are accurate. Approved.

## Checks
- Lint: the repository's lint entry point was not run. `gofmt -l internal/github` reports nothing. `go vet` did not finish because the dependencies were not available locally.
- Diff coverage: skipped. The change adds only comments, with no code lines.
- The CreateLabel comment says it wraps ErrConflict when the label exists. That matches http.go:907 and the existing test at http_test.go:290.
