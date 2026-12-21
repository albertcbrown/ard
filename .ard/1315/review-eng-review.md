---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change checks the `db.Close` error in both test cleanups, as plan.md describes. It touches only the test file. Approved.

## Checks
- Lint: `make lint` was not run. The worker reported it fails on an unrelated testdata parse error. I ran `golangci-lint run ./internal/scanner/` instead, and it reported 0 issues, so the errcheck finding is gone.
- Tests: `go test ./internal/scanner/ -run SyntheticOpen` passed.
- Diff coverage: skipped; the change only wraps cleanup closures in a test file.
