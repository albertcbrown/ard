---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change deletes the unused test helper `(*harness).openIssues` and nothing else, as plan.md describes. No caller remains, and the package vets cleanly. Approved.

## Checks
- `go vet ./internal/scanner/` passed, so the test package compiles with no unused imports.
- `grep` found no remaining use of the harness method. The only other `openIssues` is `Pipeline.openIssues` in `pipeline.go`, which the change leaves alone.
- I did not run `make lint` or the full test suite, because the change only deletes a test helper.
- Diff coverage: skipped, since the change adds no code lines.
