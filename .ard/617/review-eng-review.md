---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds tests only, covering ListPRFiles and SetPRFiles (round trip, copy semantics, not-found, injected failure, panic on unknown PR). Both functions are exercised, as the issue asks. Approved.

## Checks
- `go test -cover ./internal/github/fake`: passes, 82.3% statement coverage.
- `go vet ./internal/github/fake` and `gofmt -l`: clean. No repository lint entry point was looked up separately; these fallback tools were used.
- Diff coverage: every added test line runs, and both target functions are executed.
