---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds three doc comments, each starting with the symbol name, and the comments match the code. Nothing else changes. Approved.

## Checks
- `gofmt -l internal/github`: clean.
- `go vet ./internal/github`: did not finish. It was downloading modules and produced no result, so I skipped it. `make lint` was not run.
- Diff coverage: skipped; the change is comments only.
- Minor drift: the plan's UpdateIssue comment ended with "Errors are mapped through h.fail." and the worker left that sentence out. It is harmless.
